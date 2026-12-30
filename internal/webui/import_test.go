package webui_test

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/webui"
)

func uploadRequest(t *testing.T, meta string, files map[string]string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if err := form.WriteField("meta", meta); err != nil {
		t.Fatal(err)
	}
	for name, data := range files {
		f, err := form.CreateFormFile(name, "recording")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write([]byte(data)); err != nil {
			t.Fatal(err)
		}
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", origin+"/api/sessions", &body)
	r.Header.Set("Origin", origin)
	r.Header.Set("Content-Type", form.FormDataContentType())
	return r
}

func upload(t *testing.T, h http.Handler, meta string, files map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, uploadRequest(t, meta, files))
	return w
}

func create(t *testing.T, h http.Handler, meta string, files map[string]string) string {
	t.Helper()
	w := upload(t, h, meta, files)
	var result struct{ ID string }
	if w.Code/100 != 2 || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.ID == "" {
		t.Fatalf("save session: %d %s", w.Code, w.Body.String())
	}
	return "/api/sessions/" + result.ID
}

func TestSaveAndSeekLocalAudio(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PATH", "")
	h := unlocked(t, webui.Options{Root: root}, host)
	media := "\x10\x22\x32\x41"
	path := create(t, h, `{"app":"Settings","participant":"P2","tasks":["Change theme"],"t0_epoch_ms":10000}`, map[string]string{"audio": media})
	data := fetch[workspace](t, h, "GET", path, "")
	if data.Merged || !data.Audio || data.Offset != 0 || data.Manifest.App != "Settings" || data.Manifest.Participant != "P2" || data.Manifest.T0EpochMS != 10000 || data.Manifest.Session != filepath.Base(path) || len(data.Manifest.Tasks) != 1 {
		t.Fatalf("saved session: %+v", data)
	}
	w := request(h, "GET", path+"/audio", "")
	b := w.Body.Bytes()
	if w.Code != 200 || w.Header().Get("Content-Type") != "audio/wav" || len(b) != 48 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WAVE" || binary.LittleEndian.Uint32(b[24:]) != 16000 || binary.LittleEndian.Uint32(b[40:]) != 4 || string(b[44:]) != media {
		t.Fatalf("playback: %d %q", w.Code, b)
	}
	r := httptest.NewRequest("GET", origin+path+"/audio", nil)
	r.Header.Set("Range", "bytes=46-47")
	seek := httptest.NewRecorder()
	h.ServeHTTP(seek, r)
	if seek.Code != 206 || seek.Body.String() != media[2:] {
		t.Errorf("seek: %d %q", seek.Code, seek.Body.String())
	}
	offset := filepath.Join(root, data.ID, session.AudioOffsetFile)
	if err := os.WriteFile(offset, []byte(`{"offset_seconds":-1.25}`), 0600); err != nil {
		t.Fatal(err)
	}
	if got := fetch[workspace](t, h, "GET", path, "").Offset; got != -1.25 {
		t.Errorf("offset %v", got)
	}
}

func TestImportAlignedEvidence(t *testing.T) {
	h := unlocked(t, webui.Options{Root: t.TempDir()}, host)
	path := create(t, h, `{"t0_epoch_ms":2000}`, map[string]string{"transcript": `{"id":"utt-001","t0":0.5,"t1":1.5,"text":"Save it."}`, "interactions": `{"kind":"click","t":3000,"text":"Save"}`})
	data := fetch[workspace](t, h, "GET", path, "")
	if !data.Merged || len(data.Timeline) != 2 || data.Timeline[0].T != 0.5 || data.Timeline[1].T != 1 || data.Manifest.Participant != "P1" {
		t.Fatalf("import: %+v", data)
	}
}

func TestRejectAmbiguousImportDetails(t *testing.T) {
	for _, meta := range []string{
		`{"participant":"Alice","Participant":"Bob"}`,
		`{"offset_seconds":0,"offset_\u0073econds":10}`,
		`{"t0_epoch_ms":1000,"t0_epoch_ms":2000}`,
		`null`, `{}{}`, "{}" + string(bytes.Repeat([]byte(" "), 16<<10)),
	} {
		root := t.TempDir()
		h := unlocked(t, webui.Options{Root: root}, host)
		w := upload(t, h, meta, map[string]string{"audio": "00"})
		if w.Code != http.StatusBadRequest {
			t.Errorf("ambiguous or oversized details returned %d", w.Code)
		}
		if dirs, err := os.ReadDir(root); err != nil || len(dirs) != 0 {
			t.Errorf("unexpected import after refusal: %d entries, %v", len(dirs), err)
		}
	}
}

func TestIncompleteImportLeavesLibraryAlone(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	for _, tc := range []struct{ meta, part, data string }{
		{"{}", "audio", ""},
		{"{}", "audio", "x"},
		{`{"offset_seconds":1000000001}`, "audio", "00"},
		{`{"offset_seconds":1.5}`, "transcript", `{"id":"utt-001","t0":0,"t1":1,"text":"Hello"}`},
		{"{}", "transcript", "{bad"},
		{"{}", "interactions", `{"kind":"click","t":2000}`},
		{`{"t0_epoch_ms":1}`, "interactions", `{"kind":"click"}`},
		{`{"t0_epoch_ms":-1}`, "audio", "00"},
		{`{"unknown":true}`, "audio", "00"},
		{`{}`, "other", "00"},
	} {
		w := upload(t, h, tc.meta, map[string]string{tc.part: tc.data})
		if w.Code != 400 {
			t.Errorf("%s %s: %d", tc.part, tc.meta, w.Code)
		}
		if dirs, err := os.ReadDir(root); err != nil || len(dirs) != 0 {
			t.Fatalf("invalid session published: %v %v", dirs, err)
		}
	}
}

func TestBrowserMergeExplainsEvidenceLimits(t *testing.T) {
	for _, tc := range []struct {
		name        string
		size, count int
		hint        string
	}{
		{"input row", session.MaxJSONLLine, 1, "4 MiB"},
		{"encoded row", session.MaxJSONLLine - 48, 1, "4 MiB"},
		{"combined timeline", session.MaxJSONLBytes/8 - 48, 8, "16 MiB"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			h := unlocked(t, webui.Options{Root: root}, host)
			row := `{"t0":1,"text":"` + strings.Repeat("a", tc.size) + "\"}\n"
			body := strings.Repeat(row, tc.count)
			w := upload(t, h, `{"app":"Settings","t0_epoch_ms":1000}`, map[string]string{"transcript": body})
			if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), tc.hint) || strings.Contains(w.Body.String(), root) {
				t.Errorf("import lacks safe %s limit guidance, status %d", tc.hint, w.Code)
			}
			if left, err := os.ReadDir(root); err != nil || len(left) != 0 {
				t.Fatal("failed import left session data")
			}
			if tc.count == 1 {
				dir := filepath.Join(root, "study")
				if err := os.Mkdir(dir, 0700); err != nil {
					t.Fatal(err)
				}
				if err := session.SaveManifest(dir, session.Manifest{Session: "study", T0EpochMS: 1000}); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, session.TranscriptFile), []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
				w = request(h, "POST", "/api/sessions/study/merge", "")
				if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), tc.hint) || session.HasFile(dir, session.TimelineFile) {
					t.Errorf("manual merge lacks safe %s limit guidance, status %d", tc.hint, w.Code)
				}
			}
		})
	}
}
