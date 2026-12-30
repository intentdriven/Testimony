package webui_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/intentdriven/Testimony/internal/webui"
)

func TestCanceledLibraryReadsDoNoWork(t *testing.T) {
	h := unlocked(t, webui.Options{Root: t.TempDir()}, host)
	path := sampleSession(t, h)
	for _, target := range []string{"/api/sessions", path, path + "/analysis", path + "/report", path + "/export"} {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		r := httptest.NewRequest(http.MethodGet, origin+target, nil).WithContext(ctx)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Body.Len() != 0 {
			t.Errorf("serialized %d bytes for a canceled library read", w.Body.Len())
		}
	}
}
