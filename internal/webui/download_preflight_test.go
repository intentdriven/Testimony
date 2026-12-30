package webui_test

import (
	"strconv"
	"testing"

	"github.com/intentdriven/Testimony/internal/webui"
)

func TestDocumentPreflightDoesNotCopyBody(t *testing.T) {
	h := unlocked(t, webui.Options{Root: t.TempDir()}, host)
	path := sampleSession(t, h)
	for _, suffix := range []string{"/report?timeline=1", "/analysis"} {
		get := request(h, "GET", path+suffix, "")
		head := request(h, "HEAD", path+suffix, "")
		if get.Code != 200 || get.Body.Len() == 0 || head.Code != 200 || head.Body.Len() != 0 {
			t.Errorf("%s: GET status %d, HEAD status %d, copied %d bytes during preflight", suffix, get.Code, head.Code, head.Body.Len())
		}
		if head.Header().Get("Content-Length") != strconv.Itoa(get.Body.Len()) ||
			head.Header().Get("Content-Disposition") != get.Header().Get("Content-Disposition") {
			t.Errorf("%s: mismatched download metadata", suffix)
		}
	}
}
