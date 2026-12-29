package webui_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/Testimony/internal/webui"
)

const host = "127.0.0.1:39433"
const origin = "http://" + host

func request(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, origin+path, strings.NewReader(body))
	if method == "POST" {
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestLocalWorkspace(t *testing.T) {
	handler := webui.NewHandler(webui.Options{Root: t.TempDir()}, host)
	for _, path := range []string{"/", "/app.js", "/app.css", "/export.js", "/screen.js", "/webm.js", "/replay.js", "/api/sessions"} {
		w := request(handler, "GET", path, "")
		if w.Code != 200 || w.Body.Len() == 0 || w.Header().Get("Cache-Control") != "no-store" || !strings.Contains(w.Header().Get("Content-Security-Policy"), "default-src 'self'") {
			t.Fatalf("%s: %d, %v", path, w.Code, w.Header())
		}
	}
	for _, tc := range []struct{ url, source, method string }{
		{"http://elsewhere.invalid/api/sessions", origin, "GET"},
		{origin + "/api/sessions", "https://elsewhere.invalid", "GET"},
		{origin + "/api/sample", "", "POST"},
		{origin + "/api/sample", "null", "POST"},
	} {
		r := httptest.NewRequest(tc.method, tc.url, http.NoBody)
		r.Header.Set("Origin", tc.source)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != http.StatusForbidden {
			t.Errorf("%+v: got %d", tc, w.Code)
		}
	}
	for _, path := range []string{"/api/unknown", "/manifest.json", "/assets/"} {
		w := request(handler, "GET", path, "")
		if w.Code != 404 {
			t.Errorf("%s: %d", path, w.Code)
		}
	}
}

type delayedResponse struct {
	*httptest.ResponseRecorder
	started, release chan struct{}
}

func (w delayedResponse) Write(b []byte) (int, error) {
	select {
	case w.started <- struct{}{}:
	default:
	}
	<-w.release
	return w.ResponseRecorder.Write(b)
}

// The committed result is already visible. Holding up its delivery to one
// tab must not prevent another tab from working with the saved state.
func delayResponse(t *testing.T, h http.Handler, r *http.Request) func() {
	t.Helper()
	w := delayedResponse{httptest.NewRecorder(), make(chan struct{}, 1), make(chan struct{})}
	done := make(chan struct{})
	go func() {
		defer close(done)
		h.ServeHTTP(w, r)
	}()
	select {
	case <-w.started:
	case <-done:
		t.Fatal("missing response body")
	case <-time.After(5 * time.Second):
		close(w.release)
		t.Fatal("waiting for the first response")
	}
	return func() {
		close(w.release)
		<-done
		if w.Code != 200 {
			t.Errorf("first tab returned %d", w.Code)
		}
	}
}

func checkDelayedResponse(t *testing.T, h http.Handler, path, body, other string, want int) {
	t.Helper()
	r := httptest.NewRequest("POST", origin+path, strings.NewReader(body))
	r.Header.Set("Origin", origin)
	r.Header.Set("Content-Type", "application/json")
	release := delayResponse(t, h, r)
	code := make(chan int, 1)
	go func() { code <- request(h, "POST", other, body).Code }()
	select {
	case status := <-code:
		if status != want {
			t.Errorf("second tab returned %d, want %d", status, want)
		}
		release()
	case <-time.After(time.Second):
		t.Error("the first response blocked work in another tab")
		release()
		<-code
	}
}

func TestDelayedReviewResponse(t *testing.T) {
	h := webui.NewHandler(webui.Options{Root: t.TempDir()}, host)
	path := sampleSession(t, h)
	before := fetch[workspace](t, h, "GET", path, "")
	body := `{"finding":"F-002","verdict":"confirmed","revision":"` + before.Revision + `"}`
	checkDelayedResponse(t, h, path+"/review", body, path+"/review", 409)
}

func TestDelayedSpeechResponse(t *testing.T) {
	h := speechLibrary(t, speechFixture)
	save := func() string {
		return create(t, h, "{}", map[string]string{"audio": strings.Repeat("\x00", 32000)}) + "/transcribe"
	}
	checkDelayedResponse(t, h, save(), "", save(), 200)
}

func TestDelayedImportResponse(t *testing.T) {
	h := speechLibrary(t, speechFixture)
	release := delayResponse(t, h, uploadRequest(t, "{}", map[string]string{"audio": strings.Repeat("\x00", 32000)}))
	defer release()
	lib := fetch[struct{ Sessions []struct{ ID string } }](t, h, "GET", "/api/sessions", "")
	if len(lib.Sessions) != 1 {
		t.Fatal("missing recording")
	}
	path := "/api/sessions/" + lib.Sessions[0].ID
	if w := request(h, "POST", path+"/transcribe", ""); w.Code != 200 {
		t.Errorf("cannot transcribe a published recording, status %d", w.Code)
	}
}
