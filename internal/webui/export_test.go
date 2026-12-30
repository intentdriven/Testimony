package webui_test

import (
	"archive/zip"
	"bytes"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/Testimony/internal/report"
	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/webui"
)

type exportPreview struct {
	Files                             []string
	ReportName, ArchiveName, Revision string
}

func TestExportDownloadNames(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	var last string
	for _, id := range []string{"copy-1", "copy-2"} {
		dir := filepath.Join(root, id)
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		m := session.Manifest{
			Session: "../untrusted", App: "Save settings\r\n\"/../" + strings.Repeat("!", 300),
			Participant: "Alice", T0EpochMS: 1704067200000,
		}
		if err := session.SaveManifest(dir, m); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, session.TimelineFile), nil, 0600); err != nil {
			t.Fatal(err)
		}
		path := "/api/sessions/" + id
		res := request(h, "GET", path+"/report", "")
		disposition := res.Header().Get("Content-Disposition")
		if res.Code != 200 || !regexp.MustCompile(`^attachment; filename="testimony-save-settings-2024-01-01-[a-f0-9]{12}-report\.md"$`).MatchString(disposition) || last == disposition {
			t.Fatalf("report download name: %q, previous %q", disposition, last)
		}
		last = disposition
		preview := fetch[exportPreview](t, h, "GET", path+"/export", "")
		if disposition != `attachment; filename="`+preview.ReportName+`"` || preview.ArchiveName != strings.TrimSuffix(preview.ReportName, "-report.md")+"-session.zip" {
			t.Fatalf("inconsistent download names: %+v", preview)
		}
		if !slices.Equal(preview.Files, []string{"report.md", "manifest.json", "timeline.jsonl"}) {
			t.Fatalf("unexpected preview without a saved report: %v", preview.Files)
		}
	}
}

func TestReportFromRecordingDialogCannotAcquireNewSpeech(t *testing.T) {
	h := speechLibrary(t, speechFixture)
	path := create(t, h, "{}", map[string]string{"audio": "00"})
	early := path + "/report?recording=1"
	if r := request(h, "GET", early, ""); r.Code != 200 || !strings.Contains(r.Body.String(), "Timeline unavailable") {
		t.Fatalf("early report: %d", r.Code)
	}
	if r := request(h, "POST", path+"/transcribe", ""); r.Code != 200 {
		t.Fatalf("second tab: %d", r.Code)
	}
	for _, method := range []string{"HEAD", "GET"} {
		r := request(h, method, early, "")
		if r.Code != 409 || r.Header().Get("Content-Disposition") != "" || strings.Contains(r.Body.String(), "Hello.") {
			t.Errorf("%s: stale download accepted after transcription, status %d", method, r.Code)
		}
	}
	if r := request(h, "GET", path+"/report", ""); r.Code != 200 || !strings.Contains(r.Body.String(), "Hello.") {
		t.Errorf("the fresh choice omits the new speech: %d", r.Code)
	}
	for _, query := range []string{"?recording=0", "?recording=1&recording=0", "?recording="} {
		if r := request(h, "GET", path+"/report"+query, ""); r.Code != 400 || r.Header().Get("Content-Disposition") != "" {
			t.Errorf("bad recording selection %s: %d", query, r.Code)
		}
	}
}

func TestTimelineReportCannotBecomeARecordingSummary(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	path := sampleSession(t, h)
	url := path + "/report?timeline=1"
	if r := request(h, "GET", url, ""); r.Code != 200 || !strings.Contains(r.Body.String(), "**Utterances:** 10") {
		t.Errorf("expected the merged report, status %d", r.Code)
	}
	if r := request(h, "GET", url+"&recording=1", ""); r.Code != 400 {
		t.Errorf("contradictory report choices returned %d", r.Code)
	}
	timeline := filepath.Join(root, filepath.Base(path), session.TimelineFile)
	if err := os.Rename(timeline, timeline+".save"); err != nil {
		t.Fatal(err)
	}
	for _, method := range []string{"HEAD", "GET"} {
		r := request(h, method, url, "")
		if r.Code != 409 || r.Header().Get("Content-Disposition") != "" || strings.Contains(r.Body.String(), "Timeline unavailable") {
			t.Errorf("%s after losing the timeline: expected a conflict without a report, got %d", method, r.Code)
		}
	}
	if r := request(h, "GET", path+"/report?recording=1", ""); r.Code != 200 || !strings.Contains(r.Body.String(), "Timeline unavailable") {
		t.Errorf("explicit recording summary failed, status %d", r.Code)
	}
}

func TestExportBeforeTranscription(t *testing.T) {
	for _, video := range []string{"", webm, mp4} {
		root := t.TempDir()
		h := unlocked(t, webui.Options{Root: root}, host)
		files := map[string]string{"audio": "123456"}
		want := []string{session.ReportFile, session.ManifestFile, session.AudioFile}
		if video != "" {
			files["video"] = video
			want = append(want, map[string]string{webm: session.ScreenWebMFile, mp4: session.ScreenFile}[video])
		}
		path := create(t, h, `{"app":"Settings","participant":"P1","tasks":["Save changes"]}`, files)
		dir := filepath.Join(root, filepath.Base(path))
		md := request(h, "GET", path+"/report", "")
		if md.Code != 200 {
			t.Fatalf("report before transcription: %d", md.Code)
		}
		body := md.Body.String()
		for _, s := range []string{"Settings", "P1", "Save changes", "[Audio](audio.wav)", "Timeline unavailable"} {
			if !strings.Contains(body, s) {
				t.Errorf("missing %q in %s", s, body)
			}
		}
		if strings.Contains(body, "**Duration:**") || strings.Contains(body, "**Utterances:**") ||
			strings.Contains(body, "(transcript.jsonl)") || strings.Contains(body, "[Screen recording]") != (video != "") {
			t.Errorf("unexpected timeline statistics or links: %s", body)
		}
		preview := fetch[exportPreview](t, h, "GET", path+"/export", "")
		if !slices.Equal(preview.Files, want) {
			t.Fatalf("fresh inventory: %v, want %v", preview.Files, want)
		}
		endpoint := path + "/archive?revision=" + preview.Revision
		if res := request(h, "HEAD", endpoint, ""); res.Code != 200 || res.Body.Len() != 0 {
			t.Fatalf("preflight before transcription: %d", res.Code)
		}
		archive := request(h, "GET", endpoint, "")
		z, err := zip.NewReader(bytes.NewReader(archive.Body.Bytes()), int64(archive.Body.Len()))
		if err != nil || len(z.File) != len(want) {
			t.Fatalf("archive before transcription: %d %v", archive.Code, err)
		}
		for _, name := range want {
			expected := md.Body.Bytes()
			if name != session.ReportFile {
				expected, err = os.ReadFile(filepath.Join(dir, name))
				if err != nil {
					t.Fatal(err)
				}
			}
			got, err := fs.ReadFile(z, name)
			if err != nil || !bytes.Equal(expected, got) {
				t.Errorf("archive changed %s: %v", name, err)
			}
		}
		for _, name := range []string{session.ReportFile, session.TimelineFile, session.TranscriptFile} {
			if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
				t.Errorf("export created %s", name)
			}
		}
		if _, err := report.Render(dir, report.DefaultWindow); err == nil {
			t.Error("the CLI report requires a timeline")
		}
		if err := os.WriteFile(filepath.Join(dir, session.TimelineFile), []byte("malformed"), 0600); err != nil {
			t.Fatal(err)
		}
		if res := request(h, "GET", endpoint, ""); res.Code != 409 {
			t.Errorf("stale selection returned %d", res.Code)
		}
		if res := request(h, "GET", path+"/report", ""); res.Code != 422 {
			t.Errorf("existing invalid timeline used recording fallback: %d", res.Code)
		}
	}
}

func TestExportCompleteSession(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	path := sampleSession(t, h)
	dir := filepath.Join(root, filepath.Base(path))
	for name, data := range map[string]string{
		"report.md": "outdated", "audio.wav": strings.Repeat("\x00\xff", 150000),
		"audio.offset.json": `{"offset_seconds":1}`, "screen.mp4": "screen",
		"screen.webm": "webm", "terminal.cast": "raw cast", "events.rrweb.jsonl": "raw browser",
		"notes.txt": "private notes", "other.jsonl": "unrelated", ".testimony.tmp-1": "staged",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "other"), 0700); err != nil {
		t.Fatal(err)
	}
	preview := fetch[exportPreview](t, h, "GET", path+"/export", "")
	want := []string{"audio.offset.json", "audio.wav", "events.rrweb.jsonl", "findings.jsonl",
		"interactions.jsonl", "manifest.json", "refs.jsonl", "report.md", "screen.mp4", "screen.webm",
		"terminal.cast", "tests.jsonl", "timeline.jsonl", "transcript.jsonl"}
	if len(preview.Files) == 0 || preview.Files[0] != "report.md" || !regexp.MustCompile(`^[a-f0-9]{64}$`).MatchString(preview.Revision) {
		t.Fatalf("bad preview: %+v", preview)
	}
	names := slices.Clone(preview.Files)
	slices.Sort(names)
	if !slices.Equal(names, want) {
		t.Fatalf("preview files: %q, want %q", names, want)
	}
	endpoint := path + "/archive?revision=" + preview.Revision
	head := request(h, "HEAD", endpoint, "")
	if head.Code != 200 || head.Body.Len() != 0 || head.Header().Get("Content-Type") != "application/zip" {
		t.Fatalf("archive HEAD: %d, %v, %d bytes", head.Code, head.Header(), head.Body.Len())
	}
	res := httptest.NewRecorder()
	writer := &reportResponse{ResponseWriter: res}
	h.ServeHTTP(writer, httptest.NewRequest("GET", origin+endpoint, http.NoBody))
	if res.Code != 200 || res.Header().Get("Content-Type") != "application/zip" ||
		res.Header().Get("Content-Disposition") != `attachment; filename="`+preview.ArchiveName+`"` ||
		res.Header().Get("Cache-Control") != "no-store" || writer.largest > 64<<10 {
		t.Fatalf("archive: %d, %v, largest write %d", res.Code, res.Header(), writer.largest)
	}
	md, err := report.Render(dir, report.DefaultWindow)
	if err != nil {
		t.Fatal(err)
	}
	if got := request(h, "GET", path+"/report", ""); got.Code != 200 || got.Body.String() != md {
		t.Error("report download differs from the CLI")
	}
	z, err := zip.NewReader(bytes.NewReader(res.Body.Bytes()), int64(res.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	var entries []string
	for _, f := range z.File {
		entries = append(entries, f.Name)
		if !slices.Contains(want, f.Name) || !f.Mode().IsRegular() {
			t.Fatalf("unexpected ZIP entry: %q", f.Name)
		}
		body, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(body)
		body.Close()
		if err != nil {
			t.Fatal(err)
		}
		expected, err := os.ReadFile(filepath.Join(dir, f.Name))
		if err != nil {
			t.Fatal(err)
		}
		if f.Name == "report.md" {
			if string(expected) != "outdated" {
				t.Error("export changed the saved report")
			}
			expected = []byte(md)
		}
		if !bytes.Equal(got, expected) {
			t.Errorf("wrong content for %q", f.Name)
		}
	}
	if !slices.Equal(entries, preview.Files) {
		t.Errorf("ZIP %q differs from preview %q", entries, preview.Files)
	}
}

func TestExportRequiresCurrentPreview(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	path := sampleSession(t, h)
	dir := filepath.Join(root, filepath.Base(path))
	preview := fetch[exportPreview](t, h, "GET", path+"/export", "")
	for _, query := range []string{"", "?revision=bad", "?revision=" + strings.Repeat("a", 1024), "?revision=" + preview.Revision + "&revision=other"} {
		res := request(h, "GET", path+"/archive"+query, "")
		if res.Code != 400 || res.Header().Get("Content-Disposition") != "" {
			t.Errorf("invalid revision accepted: %d", res.Code)
		}
	}
	for _, change := range []struct{ name, data string }{
		{"terminal.cast", "private recording"},
		{"terminal.cast", "more private recording data"},
	} {
		if err := os.WriteFile(filepath.Join(dir, change.name), []byte(change.data), 0600); err != nil {
			t.Fatal(err)
		}
		for _, method := range []string{"HEAD", "GET"} {
			res := request(h, method, path+"/archive?revision="+preview.Revision, "")
			if res.Code != 409 || res.Header().Get("Content-Disposition") != "" || strings.Contains(res.Body.String(), "private") {
				t.Fatalf("%s stale archive: %d, %v", method, res.Code, res.Header())
			}
		}
		preview = fetch[exportPreview](t, h, "GET", path+"/export", "")
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.md"), []byte("unrelated"), 0600); err != nil {
		t.Fatal(err)
	}
	if res := request(h, "GET", path+"/archive?revision="+preview.Revision, ""); res.Code != 200 {
		t.Fatalf("refreshed archive returned %d", res.Code)
	}
}

func TestExportRefusesUnsafeFiles(t *testing.T) {
	for _, kind := range []string{"symlink", "FIFO", "directory"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			h := unlocked(t, webui.Options{Root: root}, host)
			path := create(t, h, "{}", map[string]string{"transcript": `{"id":"utt-001","t0":1,"t1":2,"text":"Save it."}`})
			preview := fetch[exportPreview](t, h, "GET", path+"/export", "")
			file := filepath.Join(root, filepath.Base(path), session.AudioFile)
			var err error
			switch kind {
			case "symlink":
				target := filepath.Join(root, "private")
				if err := os.WriteFile(target, []byte("private"), 0600); err != nil {
					t.Fatal(err)
				}
				err = os.Symlink(target, file)
			case "FIFO":
				err = syscall.Mkfifo(file, 0600)
			case "directory":
				err = os.Mkdir(file, 0700)
			}
			if err != nil {
				t.Fatal(err)
			}
			for _, endpoint := range []string{"/export", "/archive?revision=" + preview.Revision} {
				res := request(h, "GET", path+endpoint, "")
				if res.Code != 422 || strings.Contains(res.Body.String(), root) || strings.Contains(res.Body.String(), "private") || res.Header().Get("Content-Disposition") != "" {
					t.Errorf("unsafe export: %d, %v", res.Code, res.Header())
				}
			}
			if res := request(h, "GET", path+"/report", ""); res.Code != 200 || strings.Contains(res.Body.String(), "private") {
				t.Errorf("standalone report with unsafe media: %d", res.Code)
			}
		})
	}
}

func TestExportChecksReportBeforeSendingZIP(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	path := sampleSession(t, h)
	dir := filepath.Join(root, filepath.Base(path))
	if err := os.WriteFile(filepath.Join(dir, session.TimelineFile), []byte("private notes"), 0600); err != nil {
		t.Fatal(err)
	}
	preview := fetch[exportPreview](t, h, "GET", path+"/export", "")
	for _, method := range []string{"HEAD", "GET"} {
		res := request(h, method, path+"/archive?revision="+preview.Revision, "")
		if res.Code != 422 || res.Header().Get("Content-Disposition") != "" || strings.Contains(res.Body.String(), "private") || strings.Contains(res.Body.String(), root) {
			t.Errorf("%s invalid timeline: %d, %v", method, res.Code, res.Header())
		}
	}
}

func TestExportReleasesLocksBeforeStreaming(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	path := sampleSession(t, h)
	dir := filepath.Join(root, filepath.Base(path))
	before := fetch[workspace](t, h, "GET", path, "")
	preview := fetch[exportPreview](t, h, "GET", path+"/export", "")
	endpoint := path + "/archive?revision=" + preview.Revision
	lock, err := session.LockPipeline(dir)
	if err != nil {
		t.Fatal(err)
	}
	res := request(h, "GET", endpoint, "")
	lock.Close()
	if res.Code != 409 || res.Header().Get("Content-Disposition") != "" {
		t.Fatalf("archive during capture: %d", res.Code)
	}
	release := delayResponse(t, h, httptest.NewRequest("GET", origin+endpoint, nil))
	defer release()
	lock, err = session.LockPipeline(dir)
	if err != nil {
		t.Fatal("a slow download blocked the session pipeline")
	}
	lock.Close()
	done := make(chan int, 1)
	go func() {
		body := `{"finding":"F-002","verdict":"confirmed","revision":"` + before.Revision + `"}`
		done <- request(h, "POST", path+"/review", body).Code
	}()
	select {
	case code := <-done:
		if code != 200 {
			t.Fatalf("review during download returned %d", code)
		}
	case <-time.After(time.Second):
		t.Fatal("a slow download blocked review")
	}
}

type changingExport struct {
	*httptest.ResponseRecorder
	change func()
}

func (w *changingExport) Write(b []byte) (int, error) {
	if w.change != nil {
		w.change()
		w.change = nil
	}
	return w.ResponseRecorder.Write(b)
}

func TestExportProtectsReviewSnapshotDuringTransfer(t *testing.T) {
	for _, replacement := range []string{"", "modified", "modified-longer"} {
		edit := replacement != ""
		root := t.TempDir()
		h := unlocked(t, webui.Options{Root: root}, host)
		path := sampleSession(t, h)
		dir := filepath.Join(root, filepath.Base(path))
		// Make the ZIP writer flush before the review file is read.
		var content strings.Builder
		for i := range 12000 {
			content.WriteString(strconv.Itoa(i))
			content.WriteByte('\n')
		}
		if err := os.WriteFile(filepath.Join(dir, session.TranscriptFile), []byte(content.String()), 0600); err != nil {
			t.Fatal(err)
		}
		const initial = "reviewed"
		file := filepath.Join(dir, session.TestsFile)
		if err := os.WriteFile(file, []byte(initial), 0600); err != nil {
			t.Fatal(err)
		}
		preview := fetch[exportPreview](t, h, "GET", path+"/export", "")
		w := &changingExport{httptest.NewRecorder(), func() {
			if edit {
				if err := os.WriteFile(file, []byte(replacement), 0600); err != nil {
					t.Fatal(err)
				}
				past := time.Unix(1, 0)
				if err := os.Chtimes(file, past, past); err != nil {
					t.Fatal(err)
				}
			} else {
				f, err := os.OpenFile(file, os.O_WRONLY|os.O_APPEND, 0)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := f.WriteString("later"); err != nil {
					t.Fatal(err)
				}
				if err := f.Close(); err != nil {
					t.Fatal(err)
				}
			}
		}}
		req := httptest.NewRequest("GET", origin+path+"/archive?revision="+preview.Revision, nil)
		func() {
			if edit {
				defer func() {
					if got := recover(); got != http.ErrAbortHandler {
						t.Errorf("in-place review edit %q during export: expected an aborted transfer, got %v", replacement, got)
					}
				}()
			}
			h.ServeHTTP(w, req)
		}()
		if w.change != nil {
			t.Fatal("the response did not start")
		}
		if !edit {
			z, err := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
			if err != nil {
				t.Fatal(err)
			}
			data, err := fs.ReadFile(z, session.TestsFile)
			if err != nil || string(data) != initial {
				t.Errorf("later verdict included in snapshot: %q, %v", data, err)
			}
		}
	}
}

func TestExportAbortsIfRecordingChangesDuringTransfer(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	path := sampleSession(t, h)
	dir := filepath.Join(root, filepath.Base(path))
	audio := filepath.Join(dir, session.AudioFile)
	video := filepath.Join(dir, session.ScreenFile)
	if err := os.WriteFile(audio, make([]byte, 256<<10), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(video, []byte("preview"), 0600); err != nil {
		t.Fatal(err)
	}
	preview := fetch[exportPreview](t, h, "GET", path+"/export", "")
	// The audio exceeds the ZIP writer's buffer, so the first write must
	// happen before the video is read. Rewrite that same open file in place.
	w := &changingExport{httptest.NewRecorder(), func() {
		if err := os.WriteFile(video, []byte("private recording"), 0600); err != nil {
			t.Fatal(err)
		}
	}}
	defer func() {
		if got := recover(); got != http.ErrAbortHandler || w.change != nil || bytes.Contains(w.Body.Bytes(), []byte("private")) {
			t.Errorf("expected transfer to abort before unreviewed video, got %v", got)
		}
	}()
	req := httptest.NewRequest("GET", origin+path+"/archive?revision="+preview.Revision, nil)
	h.ServeHTTP(w, req)
}

func TestStandaloneReportChecksSessionBeforeSending(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	path := sampleSession(t, h)
	dir := filepath.Join(root, filepath.Base(path))
	lock, err := session.LockPipeline(dir)
	if err != nil {
		t.Fatal(err)
	}
	endpoint := path + "/report?timeline=1"
	res := request(h, "GET", endpoint, "")
	lock.Close()
	if res.Code != http.StatusConflict || res.Header().Get("Content-Disposition") != "" {
		t.Errorf("unsafe report while evidence changes: %d", res.Code)
	}
	findings, err := os.Open(filepath.Join(dir, session.FindingsFile))
	if err != nil {
		t.Fatal(err)
	}
	defer findings.Close()
	if err := syscall.Flock(int(findings.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatal(err)
	}
	res = request(h, "HEAD", endpoint, "")
	if res.Code != http.StatusConflict || res.Header().Get("Content-Disposition") != "" {
		t.Errorf("report during a verdict: %d", res.Code)
	}
	if err := syscall.Flock(int(findings.Fd()), syscall.LOCK_UN); err != nil {
		t.Fatal(err)
	}
	release := delayResponse(t, h, httptest.NewRequest("GET", origin+endpoint, nil))
	defer release()
	lock, err = session.LockPipeline(dir)
	if err != nil {
		t.Fatal("the report kept the session locked during transfer")
	}
	lock.Close()
	if err := syscall.Flock(int(findings.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatal("the report kept findings locked during transfer")
	}
}
