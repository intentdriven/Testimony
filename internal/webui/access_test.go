package webui_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/webui"
)

func TestPrivateLibraryRequiresLaunchLink(t *testing.T) {
	root := t.TempDir()
	h := newApp(t, webui.Options{Root: root}, host)
	for _, tc := range []struct{ method, path string }{
		{"GET", "/api/sessions"},
		{"GET", "/api/speech"},
		{"HEAD", "/api/sessions/example/report"},
		{"POST", "/api/sample"},
		{"POST", "/api/sessions"},
	} {
		r := httptest.NewRequest(tc.method, origin+tc.path, http.NoBody)
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s %s: expected private link requirement, got %d", tc.method, tc.path, w.Code)
		}
		if !strings.Contains(w.Body.String(), "private link") || w.Header().Get("Cache-Control") != "no-store" {
			t.Error("expected private recovery instructions and no-store")
		}
	}
	if files, err := os.ReadDir(root); err != nil || len(files) != 0 {
		t.Error("an unauthorized request wrote a session")
	}
}

func newApp(t testing.TB, opts webui.Options, address string) *webui.Handler {
	t.Helper()
	h, err := webui.NewHandler(opts, address)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func withKey(h http.Handler, key string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Authorization", "Bearer "+key)
		h.ServeHTTP(w, r)
	})
}

func launchKey(t testing.TB, h *webui.Handler) string {
	t.Helper()
	key, ok := strings.CutPrefix(h.LaunchURL(), origin+"/#access=")
	if !ok || len(key) < 32 || len(h.LaunchURL())+len("  Private  ") > 80 {
		t.Fatal("missing private launch fragment")
	}
	return key
}

// Existing endpoint tests run through the same authorization gate as the app.
func unlocked(t testing.TB, opts webui.Options, address string) http.Handler {
	t.Helper()
	h := newApp(t, opts, address)
	return withKey(h, launchKey(t, h))
}

func TestPrivateLaunchAndScopedDownloads(t *testing.T) {
	opts := webui.Options{Root: t.TempDir()}
	h := newApp(t, opts, host)
	key := launchKey(t, h)
	other := newApp(t, opts, host)
	if res := request(withKey(other, key), "GET", "/api/sessions", ""); res.Code != 401 {
		t.Error("launch key reused across runs")
	}
	if res := request(h, "GET", "/", ""); res.Code != 200 || strings.Contains(res.Body.String(), key) {
		t.Error("the public shell must not disclose library access")
	}
	allowed := withKey(h, key)
	first := sampleSession(t, allowed)
	second := sampleSession(t, allowed)
	view := fetch[struct {
		Links struct{ Audio, Video, Report, Analysis string }
	}](t, allowed, "GET", first, "")
	zip := fetch[struct{ ArchiveURL string }](t, allowed, "GET", first+"/export", "")
	for _, link := range []string{view.Links.Audio, view.Links.Video, view.Links.Report, view.Links.Analysis, zip.ArchiveURL} {
		if !strings.HasPrefix(link, first+"/") || strings.Contains(link, key) {
			t.Fatal("download should contain only a resource-specific grant")
		}
		for _, method := range []string{"GET", "HEAD"} {
			if got := request(h, method, link, ""); got.Code != 200 {
				t.Errorf("authorized %s failed with status %d", method, got.Code)
			}
		}
		for _, wrong := range []string{strings.Replace(link, first, second, 1), link + "&changed=1"} {
			if request(h, "GET", wrong, "").Code != 401 {
				t.Error("download grant authorized another target")
			}
		}
		if request(other, "GET", link, "").Code != 401 || request(h, "POST", link, "").Code != 401 {
			t.Error("download grant authorized another run or a write")
		}
	}
	if request(h, "GET", strings.Replace(view.Links.Audio, "/audio?", "/video?", 1), "").Code != 401 {
		t.Error("audio grant authorized the screen recording")
	}
	r := httptest.NewRequest("GET", origin+view.Links.Audio, http.NoBody)
	r.Header.Set("Range", "bytes=0-3")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusPartialContent || w.Body.String() != "RIFF" {
		t.Error("private media no longer supports playback ranges")
	}
}
