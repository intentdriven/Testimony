package demo

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestShutdownReleasesCaptureStreams(t *testing.T) {
	s, _ := newTestServer(t)
	srv := &http.Server{Handler: newMux(s)}
	for i := 0; i < 2; i++ {
		if err := Shutdown(srv); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []*os.File{s.interactions, s.rawEvents} {
		// Seek reports os.ErrClosed across supported Go versions. Stat
		// on Go 1.22 returns a different, internal error after close.
		if _, err := f.Seek(0, io.SeekCurrent); !errors.Is(err, os.ErrClosed) {
			t.Errorf("capture stream remains open after shutdown: %v", err)
		}
	}
}

type responseProbe struct {
	*httptest.ResponseRecorder
	onHeader func()
}

func (w responseProbe) WriteHeader(code int) {
	w.onHeader()
	w.ResponseRecorder.WriteHeader(code)
}

func TestCaptureAllowsShutdownDuringResponse(t *testing.T) {
	for _, status := range []int{http.StatusNoContent, http.StatusRequestEntityTooLarge} {
		s, _ := newTestServer(t)
		if status == http.StatusRequestEntityTooLarge {
			s.entryBytes = 1 << 30
		}
		srv := &http.Server{Handler: newMux(s)}
		w := responseProbe{httptest.NewRecorder(), func() {
			// A slow client can hold this callback beyond the shutdown
			// deadline. Detect a blocked close without hanging the test.
			if !s.mu.TryLock() {
				t.Fatal("response holds the lock needed to close the streams")
			}
			s.mu.Unlock()
			if err := Shutdown(srv); err != nil {
				t.Fatal(err)
			}
		}}
		s.handleInteraction(w, jsonPost("/api/interactions", `{"t":1,"kind":"click"}`, nil))
		if w.Code != status {
			t.Fatalf("got %d, want %d", w.Code, status)
		}
		if _, err := s.rawEvents.Seek(0, io.SeekCurrent); !errors.Is(err, os.ErrClosed) {
			t.Fatalf("capture streams not closed during response: %v", err)
		}
	}
}

type countingAppendFile struct {
	shortWriteFile
	seeks, writes int
}

func (f *countingAppendFile) Seek(off int64, whence int) (int64, error) {
	f.seeks++
	return f.shortWriteFile.Seek(off, whence)
}

func (f *countingAppendFile) Write(p []byte) (int, error) {
	f.writes++
	return f.shortWriteFile.Write(p)
}

func TestBatchAppendsOnce(t *testing.T) {
	f := &countingAppendFile{}
	lines := strings.Repeat("{\"type\":1}\n", 512)
	if err := appendRecords(f, []byte(lines), true); err != nil {
		t.Fatal(err)
	}
	if f.seeks > 1 || f.writes != 1 {
		t.Errorf("one 512-event batch made %d seeks, %d writes", f.seeks, f.writes)
	}
	if string(f.buf) != lines {
		t.Fatal("batch differs from expected JSONL")
	}
	f.fail = true
	if err := appendRecords(f, []byte("1\n[2,3,4]\n"), true); err == nil {
		t.Fatal("expected short write error")
	}
	if string(f.buf) != lines+"1\n" {
		t.Fatal("partial write should preserve every complete record")
	}
}

func TestPageHeadSendsOnlyMetadata(t *testing.T) {
	h := newMux(&server{})
	get := httptest.NewRecorder()
	h.ServeHTTP(get, httptest.NewRequest(http.MethodGet, "/", nil))
	head := httptest.NewRecorder()
	h.ServeHTTP(head, httptest.NewRequest(http.MethodHead, "/", nil))
	if head.Body.Len() != 0 || get.Body.Len() == 0 || head.Result().ContentLength != int64(get.Body.Len()) {
		t.Errorf("GET size %d, HEAD sent %d bytes with content length %d", get.Body.Len(), head.Body.Len(), head.Result().ContentLength)
	}
}

type discardPage struct{ header http.Header }

func (w discardPage) Header() http.Header       { return w.header }
func (discardPage) WriteHeader(int)             {}
func (discardPage) Write(p []byte) (int, error) { return len(p), nil }

func BenchmarkDemoPage(b *testing.B) {
	h := newMux(&server{})
	w := discardPage{make(http.Header)}
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.ServeHTTP(w, r)
	}
}

func BenchmarkDemoBatch(b *testing.B) {
	f, err := os.CreateTemp(b.TempDir(), "events")
	if err != nil {
		b.Fatal(err)
	}
	defer f.Close()
	s := server{rawEvents: f}
	data := "[" + strings.Repeat("[1,2,3],", 511) + "[1,2,3]]"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		s.handleRawEvents(w, jsonPost("/api/events", data, nil))
		if w.Code != http.StatusNoContent {
			b.Fatal(w.Code)
		}
	}
}

func TestInteractionCountsAllFields(t *testing.T) {
	s, _ := newTestServer(t)
	body := `{"t":123,"kind":"input","selector":"#notes","text":"abc","value":"λ","route":"/notes","extra":42}`
	w := httptest.NewRecorder()
	s.handleInteraction(w, jsonPost("/api/interactions", body, nil))
	if w.Code != http.StatusNoContent {
		t.Fatal(w.Code)
	}
	if want := int64(entryLenFor(t, body, s.t0)); s.entryBytes != want {
		t.Errorf("charged %d bytes, expected %d", s.entryBytes, want)
	}
}

func BenchmarkDemoInteraction(b *testing.B) {
	f, err := os.CreateTemp(b.TempDir(), "interactions")
	if err != nil {
		b.Fatal(err)
	}
	defer f.Close()
	s := server{interactions: f, t0: 1}
	data := `{"t":123,"kind":"input","selector":"#notes","text":"` + strings.Repeat("text", 1024) + `"}`
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if i%1000 == 0 {
			if err := f.Truncate(0); err != nil {
				b.Fatal(err)
			}
			if _, err := f.Seek(0, 0); err != nil {
				b.Fatal(err)
			}
			s.entryBytes = 0
			s.entryCount = 0
		}
		w := httptest.NewRecorder()
		s.handleInteraction(w, jsonPost("/api/interactions", data, nil))
		if w.Code != http.StatusNoContent {
			b.Fatal(w.Code)
		}
	}
}
