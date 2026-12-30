package webui_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/webui"
)

func TestOpenAndMergeExistingCLISession(t *testing.T) {
	root := t.TempDir()
	lock, err := session.Create(root, time.UnixMilli(2000), session.Manifest{App: "Review"})
	if err != nil {
		t.Fatal(err)
	}
	dir := lock.Name()
	defer lock.Close()
	if err := os.WriteFile(filepath.Join(dir, session.InteractionsFile), []byte(`{"t":3500,"kind":"click","text":"Save"}`), 0600); err != nil {
		t.Fatal(err)
	}
	h := unlocked(t, webui.Options{Root: root}, host)
	path := "/api/sessions/" + filepath.Base(dir)
	data := fetch[workspace](t, h, "GET", path, "")
	if data.Merged {
		t.Fatal("opening merged unfinished inputs")
	}
	if w := request(h, "POST", path+"/merge", ""); w.Code != http.StatusConflict {
		t.Errorf("active recording: %d", w.Code)
	}
	lock.Close()
	if w := request(h, "POST", path+"/merge", ""); w.Code != 200 {
		t.Fatalf("merge: %d %s", w.Code, w.Body.String())
	}
	data = fetch[workspace](t, h, "GET", path, "")
	if !data.Merged || len(data.Timeline) != 1 || data.Timeline[0].T != 1.5 {
		t.Fatalf("timeline: %+v", data)
	}
	if w := request(h, "POST", path+"/merge", ""); w.Code != 409 {
		t.Fatalf("replacing saved timeline: %d", w.Code)
	}
}

func TestAnalysisRoundTrip(t *testing.T) {
	h := unlocked(t, webui.Options{Root: t.TempDir()}, host)
	path := create(t, h, `{"app":"Settings"}`, map[string]string{"transcript": `{"id":"utt-001","t0":0.5,"t1":1.5,"text":"Nothing happened."}`})
	prompt := request(h, "GET", path+"/analysis", "")
	if prompt.Code != 200 || !strings.Contains(prompt.Body.String(), "Nothing happened.") || !strings.Contains(prompt.Body.String(), "testimony-analysis/v1") || !strings.Contains(prompt.Header().Get("Content-Disposition"), "attachment") {
		t.Fatalf("analysis request: %d %.140s", prompt.Code, prompt.Body.String())
	}
	if got := prompt.Header().Get("Content-Length"); got != strconv.Itoa(prompt.Body.Len()) {
		t.Errorf("request size %q, want %d bytes", got, prompt.Body.Len())
	}
	const answer = `{"findings":[{"id":"F-001","t":0.5,"type":"bug","severity":3,"quote":"Nothing happened.","evidence":["utt-001"],"status":"confirmed"}]}`
	invalid := strings.Replace(answer, "Nothing happened.", "Invented quotation.", 1)
	if w := request(h, "POST", path+"/findings", invalid); w.Code != 422 {
		t.Errorf("invented finding: %d", w.Code)
	}
	if w := request(h, "POST", path+"/findings", answer); w.Code != 200 {
		t.Fatalf("ingest: %d %q", w.Code, w.Body.String())
	}
	data := fetch[workspace](t, h, "GET", path, "")
	if len(data.Findings) != 1 || data.Findings[0].Status != "unverified" {
		t.Errorf("status: %+v", data.Findings)
	}
	if w := request(h, "POST", path+"/findings", answer); w.Code != 409 {
		t.Errorf("overwrite: %d", w.Code)
	}
}

func TestBrowserFollowsTheAcceptedQuote(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	path := create(t, h, `{"app":"Settings"}`, map[string]string{
		"transcript": `{"id":"utt-\u200b001","t0":3,"text":"Save\tnow."}`,
	})
	dir := filepath.Join(root, filepath.Base(path))
	saved := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	before := saved(session.TimelineFile)
	const answer = `[{"id":"F-001","t":3,"type":"idea","severity":2,"quote":"Sa\u200bve now.","evidence":["utt-001\u200b"]}]`
	if w := request(h, "POST", path+"/findings", answer); w.Code != 200 {
		t.Fatalf("ingest: %d %q", w.Code, w.Body.String())
	}
	findings := saved(session.FindingsFile)
	check := func(view workspace) {
		t.Helper()
		if len(view.Findings) != 1 || len(view.Findings[0].Evidence) != 1 ||
			view.Findings[0].Evidence[0] != "utt-001" || view.Findings[0].Quote != "Save now." {
			t.Errorf("finding cannot select the accepted quote: %+v", view.Findings)
		}
	}
	view := fetch[workspace](t, h, "GET", path, "")
	if len(view.Timeline) != 1 || view.Timeline[0].ID != "utt-001" || view.Timeline[0].Payload["text"] != "Save now." {
		t.Errorf("browser speech differs from the analysis request: %+v", view.Timeline)
	}
	check(view)
	check(fetch[workspace](t, h, "POST", path+"/review", `{"revision":"`+view.Revision+`","finding":"F-001","verdict":"confirmed"}`))
	if before != saved(session.TimelineFile) || !strings.HasPrefix(saved(session.FindingsFile), findings) {
		t.Fatal("display changed stored evidence")
	}
}

// Replace the timeline after the server is ready for an uploaded answer.
type editedTimeline struct{ edit func() }

func (r editedTimeline) Read([]byte) (int, error) {
	r.edit()
	return 0, io.EOF
}

func TestFindingsRefuseAConcurrentMerge(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	path := create(t, h, `{"app":"Settings"}`, map[string]string{"transcript": `{"id":"utt-001","t0":1,"t1":2,"text":"Save."}`})
	dir := filepath.Join(root, filepath.Base(path))
	const answer = `[{"id":"F-001","t":1,"type":"bug","severity":2,"quote":"Save.","evidence":["utt-001"]}]`
	change := editedTimeline{func() {
		err := session.WriteStringAtomicNoFollow(filepath.Join(dir, session.TimelineFile),
			`{"id":"utt-001","t":1,"src":"speech","payload":{"text":"Edit.","t1":2}}`, 0600)
		if err != nil {
			t.Fatal(err)
		}
	}}
	r := httptest.NewRequest("POST", origin+path+"/findings", io.MultiReader(change, strings.NewReader(answer)))
	r.Header.Set("Origin", origin)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 409 || !strings.Contains(w.Body.String(), "timeline") || strings.Contains(w.Body.String(), dir) || session.HasFile(dir, session.FindingsFile) {
		t.Fatalf("stale upload returned %d, saved=%t", w.Code, session.HasFile(dir, session.FindingsFile))
	}
}

func TestBusyFindingsUpload(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	path := create(t, h, `{"app":"Settings"}`, map[string]string{"transcript": `{"id":"utt-001","t0":1,"t1":2,"text":"Save."}`})
	dir := filepath.Join(root, filepath.Base(path))
	lock, err := session.LockPipeline(dir)
	if err != nil {
		t.Fatal(err)
	}
	const answer = `[{"id":"F-001","t":1,"type":"bug","severity":2,"quote":"Save.","evidence":["utt-001"]}]`
	w := request(h, "POST", path+"/findings", answer)
	lock.Close()
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "busy") || session.HasFile(dir, session.FindingsFile) {
		t.Fatalf("busy findings upload returned %d", w.Code)
	}
	if got := request(h, "POST", path+"/findings", answer).Code; got != http.StatusOK {
		t.Fatalf("same answer after unlock returned %d", got)
	}
}

func TestFirstMergeChecksOutputBeforeReadingEvidence(t *testing.T) {
	root := t.TempDir()
	lock, err := session.Create(root, time.UnixMilli(2000), session.Manifest{App: "Review"})
	if err != nil {
		t.Fatal(err)
	}
	dir := lock.Name()
	lock.Close()
	in := filepath.Join(dir, session.TranscriptFile)
	if err := os.WriteFile(in, []byte("broken row"), 0600); err != nil {
		t.Fatal(err)
	}
	h := unlocked(t, webui.Options{Root: root}, host)
	path := "/api/sessions/" + filepath.Base(dir) + "/merge"
	if err := os.Chmod(dir, 0555); err != nil {
		t.Fatal(err)
	}
	w := request(h, "POST", path, "")
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	msg := w.Body.String()
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(msg, session.TimelineFile) || !strings.Contains(msg, "writable") || strings.Contains(msg, root) || session.HasFile(dir, session.TimelineFile) {
		t.Errorf("blocked merge lacks output guidance: %d", w.Code)
	}
	if err := os.WriteFile(in, []byte(`{"id":"utt-001","t0":1,"t1":2,"text":"Save."}`), 0600); err != nil {
		t.Fatal(err)
	}
	if got := request(h, "POST", path, ""); got.Code != http.StatusOK {
		t.Fatalf("merge after restoring access: %d", got.Code)
	}
	if got := request(h, "POST", path, ""); got.Code != http.StatusConflict {
		t.Fatalf("stale merge: %d", got.Code)
	}
}
