package webui_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
	"github.com/intentdriven/Testimony/internal/webui"
)

const speechFixture = `printf '%s' '{"transcription":[{"offsets":{"from":10,"to":500},"text":"Hello."}]}' > "$7.json"`

func speechLibrary(t *testing.T, script string) http.Handler {
	t.Helper()
	return speechLibraryAt(t, t.TempDir(), script)
}

func speechLibraryAt(t *testing.T, root, script string) http.Handler {
	t.Helper()
	tools := t.TempDir()
	t.Setenv("PATH", tools)
	model := filepath.Join(tools, "example.bin")
	if err := os.WriteFile(model, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tools, "whisper-cli"), []byte("#!/bin/sh\n"+script), 0700); err != nil {
		t.Fatal(err)
	}
	return unlocked(t, webui.Options{Root: root, Model: model, Language: "en"}, host)
}

func TestCheckSpeechWithoutReloadingTheLibrary(t *testing.T) {
	home, tools := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", tools)
	model := filepath.Join(home, "other.bin")
	h := unlocked(t, webui.Options{Root: t.TempDir(), Model: model, Language: "en"}, host)
	type status struct {
		EngineReady, ModelReady, Ready, TinyReady bool
		Reason, Model                             string
	}
	check := func() status {
		return fetch[status](t, h, "GET", "/api/speech", "")
	}
	if s := check(); s.EngineReady || s.ModelReady || s.Ready || s.TinyReady || s.Model != "other.bin" || strings.Contains(s.Reason, home) {
		t.Fatalf("unconfigured: %+v", s)
	}
	if err := os.WriteFile(model, []byte("local"), 0600); err != nil {
		t.Fatal(err)
	}
	if s := check(); s.EngineReady || !s.ModelReady || s.Ready || !strings.Contains(s.Reason, "brew install whisper.cpp") {
		t.Fatalf("only the model: %+v", s)
	}
	if err := os.WriteFile(filepath.Join(tools, "whisper-cli"), []byte("#!/bin/sh\nexit 1"), 0700); err != nil {
		t.Fatal(err)
	}
	if s := check(); !s.EngineReady || !s.ModelReady || !s.Ready || s.TinyReady || s.Reason != "" {
		t.Fatalf("available: %+v", s)
	}
	if err := os.Truncate(model, 0); err != nil {
		t.Fatal(err)
	}
	if s := check(); !s.EngineReady || s.ModelReady || s.Ready || !strings.Contains(s.Reason, "model") {
		t.Fatalf("incomplete model: %+v", s)
	}
}

// Exercise the command the browser actually offers. PATH contains only
// file utilities. Both the transfer and checksum are local test doubles.
func TestSpeechDownloadPublishesOnlyVerifiedFiles(t *testing.T) {
	h := unlocked(t, webui.Options{Root: t.TempDir()}, host)
	js := request(h, "GET", "/setup.js", "").Body.String()
	_, value, ok := strings.Cut(js, "const download = ")
	if !ok || len(value) == 0 {
		t.Fatal("missing model command")
	}
	script, _, ok := strings.Cut(value[1:], value[:1]+";")
	if !ok {
		t.Fatal("incomplete model command")
	}
	tools := t.TempDir()
	for _, name := range []string{"mkdir", "mktemp", "ln", "rm", "mv"} {
		src, err := exec.LookPath(name)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(src, filepath.Join(tools, name)); err != nil {
			t.Fatal(err)
		}
	}
	const stubs = `
curl() {
  echo started >> "$HOME/calls"
  test "$3" = "-o" && printf verified > "$4" && test "$CASE" != interrupted
}
shasum() {
  read -r sum file && test -f "$file" && test "$CASE" != mismatch
}
sha256sum() {
  read -r sum file && test -f "$file"
}
case "$CASE" in
  linux) unset -f shasum ;;
  missing) unset -f shasum sha256sum ;;
esac
`
	for _, scenario := range []string{"interrupted", "mismatch", "occupied", "success", "linux", "missing"} {
		t.Run(scenario, func(t *testing.T) {
			home := t.TempDir()
			dir := filepath.Join(home, "models")
			model := filepath.Join(dir, "ggml-tiny.en.bin")
			if scenario == "occupied" {
				if err := os.Mkdir(dir, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(model, []byte("existing"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command("sh", "-c", stubs+script)
			cmd.Env = []string{"HOME=" + home, "PATH=" + tools, "CASE=" + scenario}
			if out, err := cmd.CombinedOutput(); (err == nil) != (scenario == "success" || scenario == "linux") {
				t.Errorf("unexpected command result: %v %.100s", err, out)
			}
			calls, _ := os.ReadFile(filepath.Join(home, "calls"))
			wantCalls := "started\n"
			if scenario == "occupied" || scenario == "missing" {
				wantCalls = ""
			}
			if string(calls) != wantCalls {
				t.Errorf("download attempts: %q, want %q", calls, wantCalls)
			}
			want := map[string]string{"occupied": "existing", "success": "verified", "linux": "verified"}[scenario]
			files, err := os.ReadDir(dir)
			if err != nil || len(files) > 1 || (len(files) == 0) != (want == "") {
				t.Errorf("unexpected model directory contents: %v %v", files, err)
			}
			if got, _ := os.ReadFile(model); string(got) != want {
				t.Errorf("model contains %q, want %q", got, want)
			}
		})
	}
}

func TestSpeechGuideSelectsOnlyTheLocalStarter(t *testing.T) {
	home, tools := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", tools)
	h := unlocked(t, webui.Options{Root: t.TempDir(), Model: "unavailable", Language: "en"}, host)
	script := "#!/bin/sh\n" + `test "$2" = "$HOME/models/ggml-tiny.en.bin" || exit 2
` + speechFixture
	if err := os.WriteFile(filepath.Join(tools, "whisper-cli"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(home, "models"), 0700); err != nil {
		t.Fatal(err)
	}
	tiny := filepath.Join(home, "models", "ggml-tiny.en.bin")
	if err := os.WriteFile(tiny, []byte("partial"), 0600); err != nil {
		t.Fatal(err)
	}
	path := create(t, h, "{}", map[string]string{"audio": "00"})
	post := func(query string, code int) {
		t.Helper()
		if r := request(h, "POST", path+"/transcribe"+query, ""); r.Code != code {
			t.Fatalf("transcribe %q: got %d, want %d", query, r.Code, code)
		}
	}
	post("?model=tiny.en", 503)
	post("?model=another.bin", 400)
	post("?model=tiny.en&model=base", 400)
	// Match the size of the published model with a sparse test file.
	if err := os.Truncate(tiny, 77704715); err != nil {
		t.Fatal(err)
	}
	state := fetch[struct{ Ready, TinyReady bool }](t, h, "GET", "/api/speech", "")
	if state.Ready || !state.TinyReady {
		t.Fatalf("the alternative must be opt-in: %+v", state)
	}
	post("", 503)
	post("?model=tiny.en", 200)
	other := unlocked(t, webui.Options{Root: t.TempDir(), Model: "base", Language: "fr"}, host)
	if fetch[struct{ TinyReady bool }](t, other, "GET", "/api/speech", "").TinyReady {
		t.Error("offered an English-only model for another language")
	}
	otherPath := create(t, other, "{}", map[string]string{"audio": "00"})
	if r := request(other, "POST", otherPath+"/transcribe?model=tiny.en", ""); r.Code != http.StatusBadRequest {
		t.Errorf("accepted English-only transcription for another language: %d", r.Code)
	}
}

func TestEnglishOnlyModelIsNotReadyForAnotherLanguage(t *testing.T) {
	tools := t.TempDir()
	t.Setenv("PATH", tools)
	model := filepath.Join(tools, "local.bin")
	// The magic number and vocabulary size of an English-only ggml model.
	if err := os.WriteFile(model, []byte("lmgg\x98\xca\x00\x00"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tools, "whisper-cli"), []byte("#!/bin/sh\n"+speechFixture), 0700); err != nil {
		t.Fatal(err)
	}
	for language, ready := range map[string]bool{"fr": false, "en": true} {
		h := unlocked(t, webui.Options{Root: t.TempDir(), Model: model, Language: language}, host)
		state := fetch[struct {
			EngineReady, ModelReady, Ready, EnglishOnly bool
			Reason                                      string
		}](t, h, "GET", "/api/speech", "")
		if !state.EngineReady || state.Ready != ready || state.ModelReady != ready || state.EnglishOnly == ready || strings.Contains(state.Reason, tools) {
			t.Errorf("%s: %+v", language, state)
		}
		path := create(t, h, "{}", map[string]string{"audio": "00"})
		code := http.StatusServiceUnavailable
		if ready {
			code = http.StatusOK
		}
		if r := request(h, "POST", path+"/transcribe", ""); r.Code != code || !ready && !strings.Contains(r.Body.String(), "English only") {
			t.Errorf("transcribe %s: %d %s", language, r.Code, r.Body.String())
		}
	}
}

func TestTranscribeAndMerge(t *testing.T) {
	h := speechLibrary(t, `test -s "$2" && test -s "$4" && test "$9" = en || exit 7
printf '%s' '{"transcription":[{"offsets":{"from":100,"to":560},"text":" Testing one."}]}' > "$7.json"`)
	state := fetch[struct{ Speech struct{ Ready bool } }](t, h, "GET", "/api/sessions", "")
	if !state.Speech.Ready {
		t.Error("installed speech tools missing from library")
	}
	path := create(t, h, `{"t0_epoch_ms":1000}`, map[string]string{"audio": strings.Repeat("\x00", 32000), "interactions": `{"kind":"click","t":1400}`})
	w := request(h, "POST", path+"/transcribe", "")
	if w.Code != 200 {
		t.Fatalf("transcribe: %d: %s", w.Code, w.Body.String())
	}
	data := fetch[workspace](t, h, "GET", path, "")
	if len(data.Timeline) != 2 || data.Timeline[0].T != 0.1 || data.Timeline[0].Payload["text"] != "Testing one." || data.Timeline[1].T != 0.4 {
		t.Fatalf("transcription: %+v", data.Timeline)
	}
	if next := request(h, "POST", path+"/transcribe", ""); next.Code != 409 {
		t.Errorf("existing transcript: %d", next.Code)
	}
	if md := request(h, "GET", path+"/report", ""); !strings.Contains(md.Body.String(), "Testing one.") {
		t.Errorf("missing report: %d", md.Code)
	}
}

func TestTranscribeExplainsReadOnlyTimeline(t *testing.T) {
	root := t.TempDir()
	marker := filepath.Join(t.TempDir(), "started")
	t.Setenv("SPEECH_MARKER", marker)
	h := speechLibraryAt(t, root, `: > "$SPEECH_MARKER"
`+speechFixture)
	path := create(t, h, `{"t0_epoch_ms":1000}`, map[string]string{
		"audio": strings.Repeat("\x00", 32000), "interactions": `{"kind":"click","t":1400}`,
	})
	dir := filepath.Join(root, filepath.Base(path))
	file := filepath.Join(dir, "timeline.jsonl")
	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(file, 0400); err != nil {
		t.Fatal(err)
	}
	w := request(h, "POST", path+"/transcribe", "")
	msg := w.Body.String()
	if w.Code != 422 || !strings.Contains(msg, "timeline.jsonl") || !strings.Contains(msg, "writable") || strings.Contains(msg, root) {
		t.Errorf("missing safe output guidance: status %d", w.Code)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Error("started recognition despite the blocked destination")
	}
	if after, err := os.ReadFile(file); err != nil || string(after) != string(before) {
		t.Error("changed the read-only timeline")
	}
}

func TestTranscribeAudioAfterEmptyCLIMerge(t *testing.T) {
	root := t.TempDir()
	h := speechLibraryAt(t, root, speechFixture)
	path := create(t, h, "{}", map[string]string{"audio": strings.Repeat("\x00", 32000)})
	dir := filepath.Join(root, filepath.Base(path))
	if _, _, err := timeline.Merge(dir); err != nil {
		t.Fatal(err)
	}
	if data := fetch[workspace](t, h, "GET", path, ""); !data.Merged || !data.CanTranscribe {
		t.Error("a CLI merge without inputs hid the saved recording from transcription")
	}
	if w := request(h, "POST", path+"/transcribe", ""); w.Code != 200 {
		t.Fatalf("transcribe: %d: %s", w.Code, w.Body.String())
	}
	if data := fetch[workspace](t, h, "GET", path, ""); data.CanTranscribe || len(data.Timeline) != 1 {
		t.Error("completed transcript still offers transcription")
	}
}

func TestNoSpeechToolsRequiredToKeepAudio(t *testing.T) {
	t.Setenv("PATH", "")
	h := unlocked(t, webui.Options{Root: t.TempDir(), Model: "base", Language: "en"}, host)
	state := fetch[struct {
		Speech struct {
			Ready  bool
			Reason string
		}
	}](t, h, "GET", "/api/sessions", "")
	if state.Speech.Ready || !strings.Contains(state.Speech.Reason, "whisper-cli") {
		t.Errorf("setup guidance: %+v", state)
	}
	path := create(t, h, "{}", map[string]string{"audio": "00"})
	if w := request(h, "POST", path+"/transcribe", ""); w.Code != 503 {
		t.Errorf("missing engine: %d", w.Code)
	}
	if w := request(h, "GET", path+"/audio", ""); w.Body.Len() != 46 {
		t.Error("lost recording")
	}
}

func TestStopTranscription(t *testing.T) {
	h := speechLibrary(t, "exec /bin/sleep 4")
	path := create(t, h, "{}", map[string]string{"audio": "00"})
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	r := httptest.NewRequest("POST", origin+path+"/transcribe", nil).WithContext(ctx)
	r.Header.Set("Origin", origin)
	w := httptest.NewRecorder()
	start := time.Now()
	h.ServeHTTP(w, r)
	if ctx.Err() == nil || time.Since(start) > 2*time.Second || w.Code == 200 {
		t.Errorf("transcription did not stop with request: %d %v", w.Code, time.Since(start))
	}
	if data := fetch[workspace](t, h, "GET", path, ""); data.Merged || !data.Audio {
		t.Fatal("interrupted session changed")
	}
}

func TestBusyTranscriptionRefusesAnotherSession(t *testing.T) {
	// Hold the first recognizer open until cancellation. A different session
	// tests the library limit independently of either session's file lock.
	started := filepath.Join(t.TempDir(), "started")
	t.Setenv("SPEECH_STARTED", started)
	h := speechLibrary(t, `if [ ! -f "$SPEECH_STARTED" ]; then
    : > "$SPEECH_STARTED"
    exec /bin/sleep 30
fi
`+speechFixture)
	first := create(t, h, "{}", map[string]string{"audio": "00"})
	second := create(t, h, "{}", map[string]string{"audio": "00"})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	r := httptest.NewRequest("POST", origin+first+"/transcribe", nil).WithContext(ctx)
	r.Header.Set("Origin", origin)
	w := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		h.ServeHTTP(w, r)
	}()
	defer func() {
		cancel()
		<-done
	}()
	for {
		if _, err := os.Stat(started); err == nil {
			break
		} else if !os.IsNotExist(err) {
			t.Fatal(err)
		}
		select {
		case <-done:
			t.Fatalf("first job ended before recognition: %d %s", w.Code, w.Body.String())
		case <-time.After(10 * time.Millisecond):
		}
	}
	if busy := request(h, "POST", second+"/transcribe", ""); busy.Code != http.StatusConflict || !strings.Contains(busy.Body.String(), "Another transcription") {
		t.Fatalf("concurrent job: %d %s", busy.Code, busy.Body.String())
	}
	cancel()
	<-done
	if next := request(h, "POST", second+"/transcribe", ""); next.Code != http.StatusOK {
		t.Fatalf("job after cancellation: %d %s", next.Code, next.Body.String())
	}
}

func TestTranscriptionKeepsExistingEvidenceOnFailure(t *testing.T) {
	for _, tc := range []struct{ label, timeline, events string }{
		{"timeline has speech", `{"t":0.1,"id":"utt-001","src":"speech","payload":{"text":"Preserve me."}}`, `{"kind":"click","t":1400}`},
		{"missing event", `{"t":0.4,"id":"ev-001","src":"event","payload":{"kind":"input"}}`, `{"kind":"click","t":1400}`},
		{"broken interactions", "", `{"kind":"click"}`},
	} {
		t.Run(tc.label, func(t *testing.T) {
			root := t.TempDir()
			h := speechLibraryAt(t, root, `printf '%s' '{"transcription":[{"offsets":{"from":100,"to":560},"text":"New."}]}' > "$7.json"`)
			path := create(t, h, `{"t0_epoch_ms":1000}`, map[string]string{"audio": strings.Repeat("\x00", 32000)})
			dir := filepath.Join(root, filepath.Base(path))
			if err := os.WriteFile(filepath.Join(dir, "interactions.jsonl"), []byte(tc.events), 0600); err != nil {
				t.Fatal(err)
			}
			timeline := filepath.Join(dir, "timeline.jsonl")
			if tc.timeline != "" {
				if err := os.WriteFile(timeline, []byte(tc.timeline), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if tc.label == "timeline has speech" && fetch[workspace](t, h, "GET", path, "").CanTranscribe {
				t.Error("offered to replace an existing speech timeline")
			}
			w := request(h, "POST", path+"/transcribe", "")
			if w.Code/100 != 4 {
				t.Errorf("unexpected response %d", w.Code)
			}
			if _, err := os.Stat(filepath.Join(dir, "transcript.jsonl")); !os.IsNotExist(err) {
				t.Error("partial transcript left behind")
			}
			if got, _ := os.ReadFile(timeline); string(got) != tc.timeline {
				t.Error("overwrote timeline")
			}
		})
	}
}

func TestImportWithAudioOffset(t *testing.T) {
	h := speechLibrary(t, `printf '%s' '{"transcription":[{"offsets":{"from":100,"to":560},"text":"Done."}]}' > "$7.json"`)
	for _, tc := range []struct {
		meta          string
		offset        float64
		includeEvents bool
	}{
		{`{"offset_seconds":-1.25}`, -1.25, false},
		{`{"t0_epoch_ms":1000,"offset_seconds":5}`, 5, true},
	} {
		parts := map[string]string{"audio": strings.Repeat("\x00", 32000)}
		if tc.includeEvents {
			parts["interactions"] = `{"kind":"click","t":6300}`
		}
		path := create(t, h, tc.meta, parts)
		data := fetch[workspace](t, h, "GET", path, "")
		if data.Offset != tc.offset || data.Merged != tc.includeEvents {
			t.Errorf("import clock %+v", data)
		}
		if w := request(h, "POST", path+"/transcribe", ""); w.Code != 200 {
			t.Fatalf("transcribe: %d %s", w.Code, w.Body.String())
		}
		data = fetch[workspace](t, h, "GET", path, "")
		if len(data.Timeline) == 0 || data.Timeline[0].T != 0.1+tc.offset {
			t.Errorf("timeline %+v", data.Timeline)
		}
	}
}

func TestTranscribeBlockedSession(t *testing.T) {
	root := t.TempDir()
	marker := filepath.Join(t.TempDir(), "started")
	t.Setenv("SPEECH_MARKER", marker)
	h := speechLibraryAt(t, root, `: > "$SPEECH_MARKER"
`+speechFixture)
	path := create(t, h, `{"t0_epoch_ms":1000}`, map[string]string{"audio": strings.Repeat("\x00", 32000)})
	dir := filepath.Join(root, filepath.Base(path))
	submit := func() (int, string) {
		w := request(h, "POST", path+"/transcribe", "")
		return w.Code, w.Body.String()
	}
	lock, err := session.LockPipeline(dir)
	if err != nil {
		t.Fatal(err)
	}
	code, msg := submit()
	lock.Close()
	if code != http.StatusConflict || !strings.Contains(msg, "busy") || strings.Contains(msg, root) {
		t.Errorf("busy session has no retry guidance: %d", code)
	}
	if err := os.Chmod(dir, 0555); err != nil {
		t.Fatal(err)
	}
	code, msg = submit()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if code != http.StatusUnprocessableEntity || !strings.Contains(msg, session.TranscriptFile) || !strings.Contains(msg, "writable") || strings.Contains(msg, root) {
		t.Errorf("blocked session has no safe folder guidance: %d", code)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) || session.HasFile(dir, session.TranscriptFile) {
		t.Error("started recognition before the session was writable")
	}
	if code, _ := submit(); code != http.StatusOK {
		t.Fatalf("same recording after unlock returned %d", code)
	}
}

func TestTranscribeExplainsMergedRecordLimit(t *testing.T) {
	root := t.TempDir()
	marker := filepath.Join(t.TempDir(), "started")
	t.Setenv("SPEECH_MARKER", marker)
	h := speechLibraryAt(t, root, `: > "$SPEECH_MARKER"
`+speechFixture)
	path := create(t, h, `{"t0_epoch_ms":1000}`, map[string]string{"audio": strings.Repeat("\x00", 32000)})
	dir := filepath.Join(root, filepath.Base(path))
	row := `{"t":1400,"kind":"click","text":"` + strings.Repeat("a", session.MaxJSONLLine-48) + "\"}\n"
	events := filepath.Join(dir, session.InteractionsFile)
	if err := os.WriteFile(events, []byte(row), 0600); err != nil {
		t.Fatal(err)
	}
	w := request(h, "POST", path+"/transcribe", "")
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "4 MiB") || strings.Contains(w.Body.String(), root) {
		t.Errorf("transcription lacks safe timeline limit guidance, status %d", w.Code)
	}
	if err := os.Truncate(events, session.MaxJSONLBytes+1); err != nil {
		t.Fatal(err)
	}
	w = request(h, "POST", path+"/transcribe", "")
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "16 MiB") || strings.Contains(w.Body.String(), root) {
		t.Errorf("transcription lacks safe input size guidance, status %d", w.Code)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Error("transcription should stop before launching the engine")
	}
	if session.HasFile(dir, session.TimelineFile) || session.HasFile(dir, session.TranscriptFile) || !session.HasFile(dir, session.AudioFile) {
		t.Error("unexpected evidence after a failed merge")
	}
}
