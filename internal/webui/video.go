package webui

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/intentdriven/Testimony/internal/session"
)

const videoHeaderBytes = 512 // http.DetectContentType's inspection limit

// Derive both the on-disk name and the response type from the same prefix.
// The browser remains responsible for decoding the recording.
func videoFormat(header []byte) (name, mime string) {
	mime = http.DetectContentType(header)
	switch mime {
	case "video/mp4":
		return session.ScreenFile, mime
	case "video/webm":
		// The standard library recognizes only the shared EBML signature.
		// Check the WebM DocType too, to exclude other Matroska recordings.
		if bytes.Contains(header, []byte("\x42\x82\x84webm")) {
			return session.ScreenWebMFile, mime
		}
	}
	return "", ""
}

func openVideo(dir string) (*os.File, string) {
	for _, name := range []string{session.ScreenFile, session.ScreenWebMFile} {
		f, err := session.OpenFileNoFollowRead(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		var header [videoHeaderBytes]byte
		n, err := f.ReadAt(header[:], 0)
		if err == nil || err == io.EOF {
			if file, mime := videoFormat(header[:n]); file == name {
				return f, mime
			}
		}
		f.Close()
	}
	return nil, ""
}

func (l *library) video(w http.ResponseWriter, r *http.Request, dir string, m session.Manifest) {
	f, mime := openVideo(dir)
	if f == nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", mime)
	http.ServeContent(w, r, filepath.Base(f.Name()), time.Time{}, f)
}
