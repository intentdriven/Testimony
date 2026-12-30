package webui_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/webui"
)

type workspace struct {
	ID       string
	Manifest session.Manifest
	Timeline []struct {
		T       float64
		Src, ID string
		Payload map[string]any
	}
	Findings []struct {
		ID, Quote, Status, Of string
		Evidence              []string
	}
	Revision                            string
	Audio, Video, Merged, CanTranscribe bool
	Offset                              float64
}

func fetch[T any](t *testing.T, h http.Handler, method, path, body string) T {
	t.Helper()
	res := request(h, method, path, body)
	if res.Code/100 != 2 {
		t.Fatalf("%s %s: %d %.200s", method, path, res.Code, res.Body.String())
	}
	var out T
	if err := json.Unmarshal(res.Body.Bytes(), &out); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return out
}

func sampleSession(t *testing.T, h http.Handler) string {
	t.Helper()
	id := fetch[struct{ ID string }](t, h, "POST", "/api/sample", "").ID
	if !strings.HasPrefix(id, "sample-") {
		t.Fatalf("sample id: %q", id)
	}
	return "/api/sessions/" + id
}

func TestBrowserReviewRechecksRevisionUnderAppendLock(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	path := sampleSession(t, h)
	before := fetch[workspace](t, h, "GET", path, "")
	body := `{"finding":"F-002","verdict":"rejected","revision":"` + before.Revision + `"}`
	result := make(chan int, 1)
	other := sampleSession(t, h)
	second := fetch[workspace](t, h, "GET", other, "")
	unrelated := strings.Replace(body, before.Revision, second.Revision, 1)
	// Another command holds the append lock. Start the browser request
	// while it can still read the original, undecided finding.
	err := session.AppendRecord(session.Append{
		Path:   filepath.Join(root, before.ID, session.FindingsFile),
		Record: []byte(`{"kind":"verdict","finding":"F-002","verdict":"confirmed","at":"2026-12-28"}`),
		Kind:   "verdict", Label: "verdict for F-002",
		Verify: func(io.Reader) error {
			go func() { result <- request(h, "POST", path+"/review", body).Code }()
			select {
			case status := <-result:
				t.Fatalf("review completed while another writer held the file lock: %d", status)
			case <-time.After(100 * time.Millisecond):
			}

			// A wait on one session must not stall a different study.
			done := make(chan int, 1)
			go func() { done <- request(h, "POST", other+"/review", unrelated).Code }()
			select {
			case status := <-done:
				if status != http.StatusOK {
					t.Errorf("unrelated session returned %d", status)
				}
			case <-time.After(time.Second):
				t.Error("a blocked append prevented an independent session from saving")
			}
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if code := <-result; code != http.StatusConflict {
		t.Errorf("stale browser review returned %d, want 409", code)
	}
	got := fetch[workspace](t, h, "GET", path, "")
	if got.Findings[1].Status != "confirmed" {
		t.Errorf("stale answer replaced the other writer's decision: %q", got.Findings[1].Status)
	}
	fresh := strings.Replace(body, before.Revision, got.Revision, 1)
	if code := request(h, "POST", path+"/review", fresh).Code; code != http.StatusOK {
		t.Errorf("deliberate correction after refresh returned %d", code)
	}
}

type reportResponse struct {
	http.ResponseWriter
	largest int
}

func (w *reportResponse) Write(p []byte) (int, error) {
	w.largest = max(w.largest, len(p))
	return w.ResponseWriter.Write(p)
}

func TestReportDownloadBoundsWrites(t *testing.T) {
	h := unlocked(t, webui.Options{Root: t.TempDir()}, host)
	text := strings.Repeat("Save the changes. ", 30000)
	path := create(t, h, `{"app":"Settings"}`, map[string]string{
		"transcript": `{"id":"utt-001","t0":1,"text":"` + text + `"}`,
	})
	body := httptest.NewRecorder()
	w := &reportResponse{ResponseWriter: body}
	h.ServeHTTP(w, httptest.NewRequest("GET", origin+path+"/report", http.NoBody))
	if body.Code != 200 || !strings.Contains(body.Body.String(), text) {
		t.Fatalf("incomplete report, status %d, %d bytes", body.Code, body.Body.Len())
	}
	if w.largest > 64<<10 {
		t.Errorf("export copied %d bytes into one write for a %d-byte report", w.largest, body.Body.Len())
	}
}

func TestOpenOfflineSample(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PATH", "")
	h := unlocked(t, webui.Options{Root: root}, host)
	path := sampleSession(t, h)
	lib := fetch[struct {
		Sessions []struct{ ID, App, Participant string }
	}](t, h, "GET", "/api/sessions", "")
	if len(lib.Sessions) != 1 || lib.Sessions[0].App != "testimony demo" || lib.Sessions[0].Participant != "P1" || lib.Sessions[0].ID != filepath.Base(path) {
		t.Fatalf("session library: %+v", lib)
	}
	view := fetch[workspace](t, h, "GET", path, "")
	if view.Manifest.Session != lib.Sessions[0].ID || !view.Merged || len(view.Timeline) != 20 || !view.Audio || !view.Video || view.CanTranscribe || len(view.Manifest.Tasks) != 2 {
		t.Fatalf("manifest=%+v, merged=%t, rows=%d, audio=%t, video=%t, can transcribe=%t",
			view.Manifest, view.Merged, len(view.Timeline), view.Audio, view.Video, view.CanTranscribe)
	}
	for endpoint, header := range map[string]string{"/audio": "RIFF", "/video": "\x1a\x45\xdf\xa3"} {
		r := httptest.NewRequest("GET", origin+path+endpoint, nil)
		r.Header.Set("Range", "bytes=0-3")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusPartialContent || w.Body.String() != header {
			t.Errorf("sample %s: %d, %d bytes", endpoint, w.Code, w.Body.Len())
		}
	}
	if save := view.Timeline[5]; save.ID != "ev-003" || save.T != 19.2 || save.Payload["text"] != "Save" {
		t.Errorf("first Save: %+v", save)
	}
	if len(view.Findings) != 5 || view.Findings[0].Status != "confirmed" || view.Findings[1].Status != "unverified" || view.Findings[4].Of != "F-001" || view.Revision == "" {
		t.Fatalf("findings: %+v, revision %q", view.Findings, view.Revision)
	}
	report := request(h, "GET", path+"/report", "")
	saved, err := os.ReadFile(filepath.Join(root, view.Manifest.Session, "report.md"))
	if err != nil || report.Code != 200 || report.Body.String() != string(saved) || !strings.Contains(report.Header().Get("Content-Disposition"), "attachment") {
		t.Errorf("export %v %v %v", report.Code, report.Header(), err)
	}
	if got := report.Header().Get("Content-Length"); got != fmt.Sprint(len(saved)) {
		t.Errorf("export size %q, want %d bytes", got, len(saved))
	}
	if sampleSession(t, h) == path {
		t.Fatal("sample replaced an existing session")
	}
}

func TestRejectAmbiguousReview(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	path := sampleSession(t, h)
	before := fetch[workspace](t, h, "GET", path, "")
	base := `{"revision":"` + before.Revision + `","finding":"F-002","verdict":"confirmed"`
	for _, body := range []string{
		base + `,"Verdict":"rejected"}`,
		base + `,"f\u0069nding":"F-003"}`,
		base + `,"revision":"` + before.Revision + `"}`,
		base + `} {}`, base + `}` + strings.Repeat(" ", 4096),
	} {
		if got := request(h, "POST", path+"/review", body).Code; got != http.StatusBadRequest {
			t.Errorf("ambiguous or oversized decision returned %d", got)
		}
		if fetch[workspace](t, h, "GET", path, "").Revision != before.Revision {
			t.Fatal("a refused decision changed the findings")
		}
	}
}

func TestReviewCurrentEvidence(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	path := sampleSession(t, h)
	read := func() workspace { return fetch[workspace](t, h, "GET", path, "") }
	submit := func(view workspace, value string) int {
		return request(h, "POST", path+"/review", `{"revision":"`+view.Revision+`","finding":"F-002","verdict":"`+value+`"}`).Code
	}
	before := read()
	for _, verdict := range []string{"not-a-verdict", "duplicate-of-F-002", "duplicate-of-F-099"} {
		if code := submit(before, verdict); code != 400 {
			t.Errorf("invalid %q: got %d", verdict, code)
		}
	}
	file := filepath.Join(root, before.ID, session.FindingsFile)
	prior, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if code := submit(before, "confirmed"); code != 200 {
		t.Fatalf("confirm: %d", code)
	}
	if code := submit(before, "rejected"); code != 409 {
		t.Errorf("stale review: %d", code)
	}
	current := read()
	if current.Findings[1].Status != "confirmed" || current.Revision == before.Revision {
		t.Fatal("verdict lost on reload")
	}
	md := request(h, "GET", path+"/report", "").Body.String()
	if !strings.Contains(md, "Confirmed (2)") || !strings.Contains(md, "Unverified (1)") {
		t.Errorf("export does not include latest verdict")
	}
	if code := submit(current, "duplicate-of-F-001"); code != 200 || read().Findings[1].Of != "F-001" {
		t.Errorf("duplicate: %d", code)
	}
	if code := submit(read(), "rejected"); code != 200 || read().Findings[1].Status != "rejected" {
		t.Errorf("reject: %d", code)
	}
	updated, err := os.ReadFile(file)
	if err != nil || !strings.HasPrefix(string(updated), string(prior)) || strings.Count(string(updated), "\n") != strings.Count(string(prior), "\n")+3 {
		t.Errorf("expected exactly three appended decisions: %v", err)
	}
}

func TestLibraryRecognizesOnlySessions(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	for _, item := range []struct{ id, manifest string }{
		{"project", `{"name":"Other project"}`},
		{"empty", `{"session":""}`},
		{"copied", `{"session":"source","app":"Settings"}`},
	} {
		dir := filepath.Join(root, item.id)
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, session.ManifestFile), []byte(item.manifest), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, session.AudioFile), []byte("audio"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	lib := fetch[struct{ Sessions []struct{ ID string } }](t, h, "GET", "/api/sessions", "")
	if len(lib.Sessions) != 1 || lib.Sessions[0].ID != "copied" {
		t.Errorf("unexpected sessions %+v", lib.Sessions)
	}
	for _, path := range []string{"/project", "/project/audio", "/empty", "/empty/audio", "/empty/report"} {
		if w := request(h, "GET", "/api/sessions"+path, ""); w.Code != 404 {
			t.Errorf("unexpected %s: %d", path, w.Code)
		}
	}
	if data := fetch[workspace](t, h, "GET", "/api/sessions/copied", ""); data.Manifest.Session != "source" || !data.Audio {
		t.Fatal("copied session not recognized")
	}
}

func TestBrowserMatchesReportSpeechWindow(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	const line = `{"id":"utt-001","t0":2.6,"t1":2.9,"text":"Save."}`
	path := create(t, h, "{}", map[string]string{"transcript": line})
	view := fetch[workspace](t, h, "GET", path, "")
	window, ok := view.Timeline[0].Payload["window"].([]any)
	if !ok || len(window) != 2 || window[0] != 0.1 || window[1] != 5.4 {
		t.Fatalf("expected exact inclusive report bounds [0.1, 5.4], got %v", window)
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.Base(path), session.TimelineFile))
	if err != nil || strings.Contains(string(data), "window") {
		t.Fatalf("display metadata leaked to timeline: %v", err)
	}
}

func TestVideoActionUsesReportWindow(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	path := create(t, h, `{"t0_epoch_ms":1000}`, map[string]string{
		"audio": "12", "video": webm,
		"interactions": `{"t":3600,"kind":"click","text":"Save"}`,
	})
	view := fetch[workspace](t, h, "GET", path, "")
	window, ok := view.Timeline[0].Payload["window"].([]any)
	if !ok || len(window) != 2 || window[0] != 0.1 || window[1] != 5.1 {
		t.Fatalf("expected exact action replay bounds [0.1, 5.1], got %v", window)
	}
}

func TestBrowserTimelineLeavesWordAlignmentInEvidence(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	const speech = `{"id":"utt-001","t0":0.5,"t1":1.5,"speaker":"P1","text":"Save.","words":[{"w":"Save.","t":0.65}]}`
	path := create(t, h, `{"app":"Settings"}`, map[string]string{"transcript": speech})
	timeline := filepath.Join(root, filepath.Base(path), session.TimelineFile)
	before, err := os.ReadFile(timeline)
	if err != nil || !strings.Contains(string(before), `"words"`) {
		t.Fatalf("missing word alignment in saved timeline: %v", err)
	}
	data := fetch[workspace](t, h, "GET", path, "")
	if len(data.Timeline) != 1 {
		t.Fatalf("timeline length = %d, want 1", len(data.Timeline))
	}
	row := data.Timeline[0]
	if row.T != 0.5 || row.ID != "utt-001" || row.Payload["text"] != "Save." ||
		row.Payload["speaker"] != "P1" || row.Payload["t1"] != 1.5 {
		t.Errorf("missing speech data: %+v", row)
	}
	if _, ok := row.Payload["words"]; ok {
		t.Error("session view sends unused per-word timings to the player")
	}
	after, err := os.ReadFile(timeline)
	if err != nil || string(after) != string(before) {
		t.Errorf("opening the browser view modified the saved timeline: %v", err)
	}
	prompt := request(h, "GET", path+"/analysis", "")
	if prompt.Code != 200 || !strings.Contains(prompt.Body.String(), `"words"`) || !strings.Contains(prompt.Body.String(), "0.65") {
		t.Errorf("analysis lost word timings: status %d", prompt.Code)
	}
}

func TestIncompleteTimelinePayloadRendersAnEmptyEntry(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	path := sampleSession(t, h)
	if err := os.WriteFile(filepath.Join(root, filepath.Base(path), session.TimelineFile), []byte(`{"id":"utt-001","src":"speech","t":1}`), 0600); err != nil {
		t.Fatal(err)
	}
	data := fetch[workspace](t, h, "GET", path, "")
	if len(data.Timeline) != 1 || data.Timeline[0].Payload == nil {
		t.Fatal("missing payload breaks the player and search")
	}
}

func TestReviewReturnsUpdatedFindingsWithoutReloadingTimeline(t *testing.T) {
	h := unlocked(t, webui.Options{Root: t.TempDir()}, host)
	path := sampleSession(t, h)
	before := fetch[workspace](t, h, "GET", path, "")
	state := fetch[workspace](t, h, "POST", path+"/review", `{"finding":"F-002","verdict":"confirmed","revision":"`+before.Revision+`"}`)
	if len(state.Findings) != 5 || state.Findings[1].Status != "confirmed" || state.Revision == before.Revision || state.Revision == "" || state.Timeline != nil {
		t.Fatalf("response has %d findings, %d entries, revision %q", len(state.Findings), len(state.Timeline), state.Revision)
	}
	next := fetch[workspace](t, h, "POST", path+"/review", `{"finding":"F-002","verdict":"rejected","revision":"`+state.Revision+`"}`)
	if next.Findings[1].Status != "rejected" {
		t.Fatal("cannot use the new revision")
	}
}

func BenchmarkBrowserReviewSnapshot(b *testing.B) {
	root := b.TempDir()
	dir := filepath.Join(root, "study")
	if err := os.Mkdir(dir, 0o700); err != nil {
		b.Fatal(err)
	}
	if err := session.SaveManifest(dir, session.Manifest{Session: "study"}); err != nil {
		b.Fatal(err)
	}
	var rows strings.Builder
	for i := 1; i <= 500; i++ {
		fmt.Fprintf(&rows, `{"id":"F-%03d","t":%d,"type":"bug","severity":2,"quote":"The save button is missing","evidence":["utt-001"],"status":"unverified"}`+"\n", i, i)
	}
	path := filepath.Join(dir, session.FindingsFile)
	data := []byte(rows.String())
	if err := os.WriteFile(path, data, 0o600); err != nil {
		b.Fatal(err)
	}
	h := unlocked(b, webui.Options{Root: root}, host)
	const endpoint = "/api/sessions/study"
	var view workspace
	res := request(h, "GET", endpoint, "")
	if err := json.Unmarshal(res.Body.Bytes(), &view); err != nil || len(view.Findings) != 500 {
		b.Fatalf("workspace: status %d, %v", res.Code, err)
	}
	body := `{"revision":"` + view.Revision + `","finding":"F-012","verdict":"rejected"}`
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		if err := os.Truncate(path, int64(len(data))); err != nil {
			b.Fatal(err)
		}
		b.StartTimer()
		res := request(h, "POST", endpoint+"/review", body)
		if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"status":"rejected"`) {
			b.Fatalf("review: %d, %.120s", res.Code, res.Body.String())
		}
	}
}

func makeLibrary(tb testing.TB, count, extra int) http.Handler {
	tb.Helper()
	root := tb.TempDir()
	for i := count; i > 0; i-- {
		id := fmt.Sprintf("session-%04d", i)
		dir := filepath.Join(root, id)
		if err := os.Mkdir(dir, 0700); err != nil {
			tb.Fatal(err)
		}
		if err := session.SaveManifest(dir, session.Manifest{Session: id, T0EpochMS: int64(i%3 + 1)}); err != nil {
			tb.Fatal(err)
		}
	}
	for i := 0; i < extra; i++ {
		if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("notes-%04d", i)), nil, 0600); err != nil {
			tb.Fatal(err)
		}
	}
	return unlocked(tb, webui.Options{Root: root}, host)
}

func TestLibraryOrdersEqualStartTimesByDirectory(t *testing.T) {
	const count = 267
	h := makeLibrary(t, count, 70)
	lib := fetch[struct {
		Sessions []struct {
			ID    string
			Start int64 `json:"t0_epoch_ms"`
		}
	}](t, h, "GET", "/api/sessions", "")
	if len(lib.Sessions) != count {
		t.Fatalf("got %d sessions, want %d", len(lib.Sessions), count)
	}
	for i := 1; i < count; i++ {
		prev, item := lib.Sessions[i-1], lib.Sessions[i]
		if prev.Start < item.Start || (prev.Start == item.Start && prev.ID >= item.ID) {
			t.Fatalf("wrong order: %+v before %+v", prev, item)
		}
	}
}

func BenchmarkBrowserLibrary(b *testing.B) {
	for _, tc := range []struct{ sessions, other int }{{32, 4096}, {512, 0}} {
		b.Run(fmt.Sprintf("%d_sessions_%d_files", tc.sessions, tc.other), func(b *testing.B) {
			h := makeLibrary(b, tc.sessions, tc.other)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				w := request(h, "GET", "/api/sessions", "")
				if w.Code != http.StatusOK || bytes.Count(w.Body.Bytes(), []byte(`"t0_epoch_ms"`)) != tc.sessions {
					b.Fatal("incomplete library")
				}
			}
		})
	}
}

func TestBrowserReviewUsesVisibleIDsAndRecordsOriginals(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	path := sampleSession(t, h)
	file := filepath.Join(root, filepath.Base(path), session.FindingsFile)
	const rawID = "F-\u200b001"
	data := fmt.Sprintf("{\"id\":%q,\"t\":1,\"quote\":\"Save\"}\n", rawID) +
		`{"id":"F-002","t":2,"quote":"Again"}` + "\n"
	if err := os.WriteFile(file, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	first := fetch[workspace](t, h, "GET", path, "")
	if len(first.Findings) != 2 || first.Findings[0].ID != "F-001" {
		t.Fatal("the browser must receive the visible ID")
	}
	decide := func(view workspace, index int, verdict string) workspace {
		t.Helper()
		body := fmt.Sprintf(`{"revision":%q,"finding":%q,"verdict":%q}`, view.Revision, view.Findings[index].ID, verdict)
		return fetch[workspace](t, h, "POST", path+"/review", body)
	}
	confirmed := decide(first, 0, "confirmed")
	duplicate := decide(confirmed, 1, "duplicate-of-"+confirmed.Findings[0].ID)
	current := fetch[workspace](t, h, "GET", path, "")
	if current.Revision != duplicate.Revision || current.Findings[0].Status != "confirmed" ||
		current.Findings[1].Status != "duplicate" || current.Findings[1].Of != "F-001" {
		t.Error("displayed decisions do not match the latest review")
	}
	records, err := session.ReadJSONL[struct{ ID, Finding, Of string }](file)
	if err != nil || len(records) != 4 || records[0].ID != rawID || records[2].Finding != rawID || records[3].Of != rawID {
		t.Errorf("stored review must target the original IDs, error %v", err)
	}
}

func TestReviewMissingOrReplacedFileIsAConflict(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	path := sampleSession(t, h)
	view := fetch[workspace](t, h, "GET", path, "")
	file := filepath.Join(root, filepath.Base(path), session.FindingsFile)
	original := file + ".saved"
	if err := os.Rename(file, original); err != nil {
		t.Fatal(err)
	}
	body := fmt.Sprintf(`{"revision":%q,"finding":"F-001","verdict":"rejected"}`, view.Revision)
	check := func() {
		t.Helper()
		if w := request(h, "POST", path+"/review", body); w.Code != http.StatusConflict {
			t.Errorf("expected a stale review, got %d", w.Code)
		}
	}
	check()
	if err := os.Symlink(original, file); err != nil {
		t.Fatal(err)
	}
	check()
}
