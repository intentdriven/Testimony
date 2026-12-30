package webui

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/intentdriven/Testimony/internal/report"
	"github.com/intentdriven/Testimony/internal/session"
)

// Keep download names short and safe in both a filename and a quoted HTTP
// header. Copies with the same manifest have distinct library IDs.
func exportBase(dir string, m session.Manifest) string {
	var b strings.Builder
	b.WriteString("testimony")
	separator := true
	for _, c := range m.App {
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		if !(('a' <= c && c <= 'z') || ('0' <= c && c <= '9')) {
			separator = true
			continue
		}
		if separator {
			b.WriteByte('-')
			separator = false
		}
		b.WriteByte(byte(c))
		if b.Len() >= 50 {
			break
		}
	}
	if m.T0EpochMS > 0 {
		b.WriteByte('-')
		b.WriteString(time.UnixMilli(m.T0EpochMS).UTC().Format(time.DateOnly))
	}
	id := sha256.Sum256([]byte(filepath.Base(dir)))
	return b.String() + "-" + hex.EncodeToString(id[:6])
}

var archiveInputs = [...]string{
	session.ManifestFile, session.TimelineFile, session.TranscriptFile, session.InteractionsFile,
	session.FindingsFile, session.TestsFile, session.RefsFile, session.RawEventsFile,
	session.TerminalCastFile, session.AudioOffsetFile, session.AudioFile, session.ScreenFile, session.ScreenWebMFile,
}

type archiveFile struct {
	name   string
	file   *os.File
	info   os.FileInfo
	prefix []byte
}

func (f archiveFile) reviewable() bool {
	return f.name == session.FindingsFile || f.name == session.TestsFile || f.name == session.RefsFile
}

// Only review logs grow in place. A larger file is a possible append,
// but only a matching digest of the bytes sent proves the prefix survived.
func (f archiveFile) unchanged() bool {
	current, err := f.file.Stat()
	if err != nil {
		return false
	}
	if current.Size() != f.info.Size() {
		return f.prefix != nil && current.Size() > f.info.Size()
	}
	return current.ModTime().Equal(f.info.ModTime())
}

func (f *archiveFile) pinPrefix() bool {
	h := sha256.New()
	if _, err := io.CopyN(h, io.NewSectionReader(f.file, 0, f.info.Size()), f.info.Size()); err != nil || !f.unchanged() {
		return false
	}
	f.prefix = h.Sum(nil)
	return true
}

type sessionArchive struct {
	files    []archiveFile
	revision string
	report   string
}

func (a *sessionArchive) close() {
	for _, f := range a.files {
		f.file.Close()
	}
}

// Prepare the exact same list for the preview and the download. Hold the
// pipeline and review locks only while opening files and rendering the report.
// Open descriptors survive replacements and the original sizes bound appends.
func (a *sessionArchive) prepare(ctx context.Context, dir, revision string, stream bool) int {
	lock, err := session.LockPipeline(dir)
	if err != nil {
		return http.StatusConflict
	}
	defer lock.Close()

	digest := sha256.New()
	fmt.Fprintf(digest, "%q\n", filepath.Base(dir))
	for _, name := range archiveInputs {
		f, err := session.OpenFileNoFollowRead(filepath.Join(dir, name))
		if errors.Is(err, os.ErrNotExist) && name != session.ManifestFile &&
			(name != session.TimelineFile || session.HasRecording(dir)) {
			continue
		}
		if err != nil {
			return http.StatusUnprocessableEntity
		}
		a.files = append(a.files, archiveFile{name: name, file: f})
		entry := &a.files[len(a.files)-1]
		if entry.reviewable() {
			fd := int(f.Fd())
			if session.LockReviewRead(f) != nil {
				return http.StatusConflict
			}
			defer syscall.Flock(fd, syscall.LOCK_UN)
		}
		info, err := f.Stat()
		if err != nil {
			return http.StatusUnprocessableEntity
		}
		// A writer can replace a record between open and flock. The report
		// and ZIP must both use the version currently at this name.
		current, err := os.Lstat(f.Name())
		if err != nil || !os.SameFile(current, info) {
			return http.StatusConflict
		}
		entry.info = info
		// Fingerprint file metadata, so previewing even a long recording
		// requires no media reads. The saved report is never an input.
		stat := info.Sys().(*syscall.Stat_t)
		fmt.Fprintf(digest, "%s %d %d %d %d\n", name, stat.Dev, stat.Ino, info.Size(), info.ModTime().UnixNano())
	}
	a.revision = hex.EncodeToString(digest.Sum(nil))
	if revision == "" {
		return http.StatusOK
	}
	if revision != a.revision {
		return http.StatusConflict
	}
	return a.prepareDownload(ctx, dir, stream)
}

// The caller keeps the pipeline and review locks until the report is ready.
func (a *sessionArchive) prepareDownload(ctx context.Context, dir string, stream bool) int {
	var md string
	if stream {
		var err error
		md, _, err = report.RenderExport(ctx, dir)
		if err != nil {
			return http.StatusUnprocessableEntity
		}
		// Only a GET needs to pin appendable prefixes. Oversized logs
		// cannot be reviewed and follow the ordinary no-growth rule.
		for i := range a.files {
			if ctx.Err() != nil {
				return http.StatusRequestTimeout
			}
			f := &a.files[i]
			if !f.reviewable() || f.info.Size() > session.MaxJSONLBytes {
				continue
			}
			if !f.pinPrefix() {
				return http.StatusConflict
			}
		}
	} else if report.CheckExport(ctx, dir) != nil {
		return http.StatusUnprocessableEntity
	}
	if !a.matchesInventory(dir) {
		return http.StatusConflict
	}
	a.report = md
	return http.StatusOK
}

// The report reads by name. Check the whole inventory after rendering, so
// an editor outside the locks cannot leave the report referring to added,
// replaced, edited or missing files. Streaming uses only the open descriptors.
func (a *sessionArchive) matchesInventory(dir string) bool {
	i := 0
	for _, name := range archiveInputs {
		current, err := os.Lstat(filepath.Join(dir, name))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || i == len(a.files) || a.files[i].name != name {
			return false
		}
		info := a.files[i].info
		if !os.SameFile(current, info) || current.Size() != info.Size() || !current.ModTime().Equal(info.ModTime()) {
			return false
		}
		i++
	}
	return i == len(a.files)
}

func (l *library) previewExport(w http.ResponseWriter, r *http.Request, dir string, m session.Manifest) {
	var a sessionArchive
	defer a.close()
	if status := a.prepare(r.Context(), dir, "", false); status != http.StatusOK {
		exportError(w, status)
		return
	}
	files := []string{session.ReportFile}
	for _, f := range a.files {
		files = append(files, f.name)
	}
	base := exportBase(dir, m)
	sendJSON(w, map[string]any{
		"files": files, "reportName": base + "-report.md", "archiveName": base + "-session.zip", "revision": a.revision,
		"archiveURL": l.access.download(filepath.Base(dir), "archive", "revision="+a.revision),
	})
}

func exportError(w http.ResponseWriter, status int) {
	if status == http.StatusConflict {
		http.Error(w, "The session changed or is busy. Open Export again to check the files.", status)
		return
	}
	http.Error(w, "Cannot prepare the ZIP. Check the timeline and make sure the session files are readable, regular files.", status)
}

func (l *library) archive(w http.ResponseWriter, r *http.Request, dir string, m session.Manifest) {
	revision, ok := strings.CutPrefix(r.URL.RawQuery, "revision=")
	if !ok || len(revision) != sha256.Size*2 || strings.Trim(revision, "0123456789abcdef") != "" {
		http.Error(w, "Open Export to check the files before downloading a ZIP.", http.StatusBadRequest)
		return
	}
	var a sessionArchive
	defer a.close()
	status := a.prepare(r.Context(), dir, revision, r.Method == http.MethodGet)
	if r.Context().Err() != nil {
		return
	}
	if status != http.StatusOK {
		exportError(w, status)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+exportBase(dir, m)+`-session.zip"`)
	if r.Method != http.MethodHead {
		if err := a.write(w); err != nil {
			// The response may already be streaming. Fail the transfer instead
			// of sending a successful ZIP with a truncated recording.
			panic(http.ErrAbortHandler)
		}
	}
}

func (a *sessionArchive) write(dst io.Writer) error {
	z := zip.NewWriter(dst)
	add := func(name string, src io.Reader, size int64) error {
		h := &zip.FileHeader{Name: name, Method: zip.Deflate}
		h.SetMode(0600)
		switch name {
		case session.AudioFile, session.ScreenFile, session.ScreenWebMFile:
			h.Method = zip.Store
		}
		out, err := z.CreateHeader(h)
		if err != nil {
			return err
		}
		_, err = io.CopyN(out, src, size)
		return err
	}
	if err := add(session.ReportFile, strings.NewReader(a.report), int64(len(a.report))); err != nil {
		return err
	}
	for _, f := range a.files {
		if !f.unchanged() {
			return errors.New("session file changed")
		}
		var src io.Reader = f.file
		var sum hash.Hash
		if f.prefix != nil {
			sum = sha256.New()
			src = io.TeeReader(src, sum)
		}
		if err := add(f.name, src, f.info.Size()); err != nil {
			return err
		}
		if !f.unchanged() || sum != nil && !bytes.Equal(sum.Sum(nil), f.prefix) {
			return errors.New("session file changed")
		}
	}
	return z.Close()
}
