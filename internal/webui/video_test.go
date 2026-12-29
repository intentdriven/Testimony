package webui_test

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/webui"
)

// Synthetic container signatures and a short payload, without real recordings.
const (
	webm = "\x1a\x45\xdf\xa3\x87\x42\x82\x84webm\x18\x53\x80\x67\x84data"
	mp4  = "\x00\x00\x00\x18ftypisom\x00\x00\x02\x00isommp41\x00\x00\x00\x0cmdatdata"
)

func TestSaveAndSeekScreenVideo(t *testing.T) {
	for _, tc := range []struct{ name, mime, data string }{
		{session.ScreenWebMFile, "video/webm", webm},
		{session.ScreenFile, "video/mp4", mp4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			h := webui.NewHandler(webui.Options{Root: root}, host)
			// The generic upload helper names every file "recording". Only
			// the container bytes identify the screen recording's format.
			video := tc.data + strings.Repeat("x", 8192)
			path := create(t, h, "{}", map[string]string{"audio": "12", "video": video})
			got := fetch[struct{ Audio, Video, CanTranscribe bool }](t, h, "GET", path, "")
			if !got.Audio || !got.Video || !got.CanTranscribe {
				t.Fatalf("saved media: %+v", got)
			}
			file := filepath.Join(root, filepath.Base(path), tc.name)
			if info, err := os.Lstat(file); err != nil || info.Mode() != 0600 {
				t.Fatalf("saved file: %v, %v", info, err)
			}
			w := request(h, "GET", path+"/video", "")
			if w.Code != 200 || w.Header().Get("Content-Type") != tc.mime || w.Body.String() != video {
				t.Fatalf("playback: %d %s, %d bytes", w.Code, w.Header().Get("Content-Type"), w.Body.Len())
			}
			r := httptest.NewRequest("GET", origin+path+"/video", nil)
			r.Header.Set("Range", "bytes=4-9")
			seek := httptest.NewRecorder()
			h.ServeHTTP(seek, r)
			if seek.Code != 206 || seek.Body.String() != video[4:10] || seek.Header().Get("Content-Type") != tc.mime {
				t.Errorf("seek: %d %q", seek.Code, seek.Body.String())
			}
		})
	}
}

func TestExistingScreenVideo(t *testing.T) {
	root := t.TempDir()
	h := webui.NewHandler(webui.Options{Root: root}, host)
	path := create(t, h, "{}", map[string]string{"transcript": `{"id":"utt-001","t0":1,"t1":2,"text":"Save it."}`})
	dir := filepath.Join(root, filepath.Base(path))
	check := func(data, mime string) {
		t.Helper()
		got := fetch[struct{ Video *bool }](t, h, "GET", path, "")
		if got.Video == nil || *got.Video != (data != "") {
			t.Errorf("wrong video availability, expected %q", mime)
		}
		w := request(h, "GET", path+"/video", "")
		if data == "" {
			if w.Code != 404 {
				t.Errorf("served unsafe or missing video: %d", w.Code)
			}
		} else if w.Code != 200 || w.Header().Get("Content-Type") != mime || w.Body.String() != data {
			t.Errorf("playback: %d %q", w.Code, w.Body.String())
		}
	}
	check("", "")
	video := filepath.Join(dir, session.ScreenFile)
	for _, data := range []string{"", "<html>invalid</html>", webm, mp4} {
		if err := os.WriteFile(video, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if data == mp4 {
			check(mp4, "video/mp4")
		} else {
			check("", "")
		}
	}
	if err := os.Rename(video, filepath.Join(root, "outside")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../outside", video); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, session.ScreenWebMFile), 0700); err != nil {
		t.Fatal(err)
	}
	check("", "")
}

func TestRejectScreenVideoBeforePublishing(t *testing.T) {
	root := t.TempDir()
	h := webui.NewHandler(webui.Options{Root: root}, host)
	for _, tc := range []struct {
		name, audio, reason string
		videos              []string
	}{
		{"empty", "12", "WebM or MP4", []string{""}},
		{"unsupported", "12", "WebM or MP4", []string{"<html>invalid</html>"}},
		{"matroska", "12", "WebM or MP4", []string{"\x1a\x45\xdf\xa3\x8b\x42\x82\x88matroska"}},
		{"duplicate", "12", "only one", []string{webm, mp4}},
		{"missing audio", "", "microphone", []string{webm}},
		{"incomplete audio", "1", "incomplete audio", []string{mp4}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var body bytes.Buffer
			form := multipart.NewWriter(&body)
			if err := form.WriteField("meta", "{}"); err != nil {
				t.Fatal(err)
			}
			for _, video := range tc.videos {
				part, err := form.CreateFormFile("video", "screen.webm")
				if err != nil {
					t.Fatal(err)
				}
				if _, err := part.Write([]byte(video)); err != nil {
					t.Fatal(err)
				}
			}
			if tc.audio != "" {
				if err := form.WriteField("audio", tc.audio); err != nil {
					t.Fatal(err)
				}
			}
			if err := form.Close(); err != nil {
				t.Fatal(err)
			}
			r := httptest.NewRequest("POST", origin+"/api/sessions", &body)
			r.Header.Set("Origin", origin)
			r.Header.Set("Content-Type", form.FormDataContentType())
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != 400 || !strings.Contains(w.Body.String(), tc.reason) {
				t.Errorf("rejection: %d %s", w.Code, w.Body.String())
			}
			if dirs, err := os.ReadDir(root); err != nil || len(dirs) != 0 {
				t.Fatalf("incomplete session left behind: %v %v", dirs, err)
			}
		})
	}
}
