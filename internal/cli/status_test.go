package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/Testimony/internal/sample"
	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
)

func runStatusCommand(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out string
	var code int
	msg := captureStderr(t, func() {
		out = captureStdout(t, func() { code = Run(args) })
	})
	return code, out, msg
}

func TestStatusUsesTheActualReviewQueues(t *testing.T) {
	t.Setenv("LC_ALL", "en_US.UTF-8")
	prev := os.Args
	os.Args = []string{"testimony"}
	t.Cleanup(func() { os.Args = prev })
	dir, err := sample.Create(filepath.Join(t.TempDir(), "Alice's studies"))
	if err != nil {
		t.Fatal(err)
	}
	code, out, msg := runStatusCommand(t, "status", "-session", dir.Dir)
	want := "\n  testimony status\n    testimony demo · P1\n    " + filepath.Base(dir.Dir) + "\n\n  Waiting for review\n    Findings          2\n    Test drafts       0\n    Code references   1\n\n  Run testimony review -guided -session " + session.ShellPath(dir.Dir) + "\n"
	if code != 0 || out != want || msg != "" {
		t.Fatalf("exit %d, stderr %.110s, stdout %q, want %q", code, msg, out, want)
	}
	chdir(t, dir.Dir)
	for _, id := range []string{"F-002", "F-004"} {
		if code, _, msg := runStatusCommand(t, "review", "-finding", id, "-verdict", "confirmed"); code != 0 {
			t.Fatalf("decision failed: %s", msg)
		}
	}
	code, out, msg = runStatusCommand(t, "status")
	if code != 0 || !strings.Contains(msg, "inferred") || !strings.Contains(out, "Findings          0") || !strings.HasSuffix(out, "  Run testimony review refs -guided\n") {
		t.Fatalf("after verdicts: %d, %q, %q", code, out, msg)
	}
	// Reopen the sample as it would look before the drafts were reviewed.
	rows, err := os.ReadFile(session.TestsFile)
	if err != nil {
		t.Fatal(err)
	}
	drafts, _, found := strings.Cut(string(rows), `{"kind":"decision"`)
	if !found {
		t.Fatal("sample contains no decisions")
	}
	if err := os.WriteFile(session.TestsFile, []byte(drafts), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, msg = runStatusCommand(t, "status")
	if code != 0 || !strings.Contains(out, "Test drafts       3") || !strings.HasSuffix(out, "  Run testimony review tests -guided\n") {
		t.Errorf("pending drafts: %d, %q, %q", code, out, msg)
	}
}

func TestStatusSuggestsOnlyAvailableWork(t *testing.T) {
	prev := os.Args
	os.Args = []string{"testimony"}
	t.Cleanup(func() { os.Args = prev })
	dir := manifestOnlySession(t)
	chdir(t, dir)
	check := func(note, run string) {
		t.Helper()
		code, out, msg := runStatusCommand(t, "status")
		if code != 0 || !strings.Contains(out, "No pending reviews") || !strings.Contains(out, note) || !strings.HasSuffix(out, "  Run testimony "+run+"\n") || strings.Count(out, "  Run ") != 1 {
			t.Errorf("exit %d, %s: want %s, %s in %q", code, msg, note, run, out)
		}
	}
	check("No evidence yet", "transcribe --help")
	if err := os.WriteFile(session.AudioFile, []byte("audio"), 0600); err != nil {
		t.Fatal(err)
	}
	check("Audio ready", "transcribe")
	if err := os.WriteFile(session.TranscriptFile, []byte("{\"id\":\"utt-001\",\"t0\":0,\"t1\":2,\"text\":\"Hello\"}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	check("Evidence ready", "merge")
	if code, _, msg := runStatusCommand(t, "merge"); code != 0 {
		t.Fatal(msg)
	}
	check("Timeline ready", "report")
	if _, err := os.Stat(session.ReportFile); !os.IsNotExist(err) {
		t.Fatalf("status wrote report: %v", err)
	}
	if err := os.WriteFile(session.TimelineFile, []byte("broken\n"), 0600); err != nil {
		t.Fatal(err)
	}
	code, out, msg := runStatusCommand(t, "status")
	if code != 1 || out != "" || !strings.Contains(msg, "timeline.jsonl:1") {
		t.Errorf("broken timeline: %d %q %q", code, out, msg)
	}
}

func TestStatusChecksNewerEvidenceWithoutChangingTimeline(t *testing.T) {
	dir, cast := castSession(t)
	speech := filepath.Join(dir, session.TranscriptFile)
	events := filepath.Join(dir, session.InteractionsFile)
	saved := filepath.Join(dir, session.TimelineFile)
	writeSpeech := func(text string) {
		t.Helper()
		u := timeline.Utterance{ID: "utt-001", T0: 1, T1: 2, Text: text, Words: []timeline.Word{{W: text, T: 1.1}}}
		if err := session.WriteJSONL(speech, []timeline.Utterance{u}); err != nil {
			t.Fatal(err)
		}
	}
	run := func(args ...string) string {
		t.Helper()
		code, out, msg := runStatusCommand(t, append(args, "-session", dir)...)
		if code != 0 {
			t.Fatalf("%v: %d %q", args, code, msg)
		}
		return out
	}
	stamp := func(path string, seconds int64) {
		t.Helper()
		at := time.Unix(1_700_000_000+seconds, 0)
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}
	check := func(action string) {
		t.Helper()
		before, err := os.ReadFile(saved)
		if err != nil {
			t.Fatal(err)
		}
		out := run("status")
		if !strings.Contains(out, " "+action+" -session ") || strings.Count(out, "  Run ") != 1 {
			t.Errorf("want %s in %q", action, out)
		}
		after, err := os.ReadFile(saved)
		info, statErr := os.Stat(saved)
		if err != nil || statErr != nil || string(after) != string(before) || info.ModTime().Unix() != 1_700_000_000 {
			t.Fatal("status changed the saved timeline")
		}
	}
	writeSpeech("Hello")
	run("merge")
	stamp(saved, 0)
	stamp(speech, 1)
	check("report") // identical, including word alignment
	run("import", "-cast", cast)
	stamp(events, 1)
	check("merge")
	run("merge")
	stamp(saved, 0)
	check("report")
	run("import", "-cast", cast)
	stamp(events, 2)
	check("report") // unchanged re-import
	run("import", "-cast", cast, "-offset", "3")
	stamp(events, 3)
	check("merge") // same number of entries but a changed clock
	run("merge")
	stamp(saved, 0)
	stamp(events, -1)
	writeSpeech("Changed")
	stamp(speech, 4)
	check("merge")
	stamp(speech, -1)
	check("report") // later timeline edits take precedence
	if err := os.WriteFile(speech, []byte("not JSON\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stamp(speech, 5)
	if code, out, msg := runStatusCommand(t, "status", "-session", dir); code != 1 || out != "" || !strings.Contains(msg, "transcript.jsonl:1") {
		t.Errorf("unreadable newer evidence: %d, %q, %q", code, out, msg)
	}
}

func TestStatusDetectsChangedInteractionAnchor(t *testing.T) {
	dir, man := newerEvents(t, 2)
	before := time.Unix(1_700_000_000, 0)
	after := before.Add(time.Hour)
	if err := os.Chtimes(filepath.Join(dir, session.InteractionsFile), before, before); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		t0      int64
		command string
	}{
		{1000, "report"}, // only a label changed
		{1100, "merge"},  // the same events now occur 100 ms earlier
	} {
		man.App, man.T0EpochMS = "Settings", tc.t0
		if err := session.SaveManifest(dir, man); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(filepath.Join(dir, session.ManifestFile), after, after); err != nil {
			t.Fatal(err)
		}
		code, out, msg := runStatusCommand(t, "status", "-session", dir)
		if code != 0 || !strings.Contains(out, " "+tc.command+" -session ") {
			t.Errorf("anchor %d: want %s, got %d, %q, %q", tc.t0, tc.command, code, out, msg)
		}
	}
}

func TestStatusComparesEffectiveSpeechTimes(t *testing.T) {
	dir := manifestOnlySession(t)
	before, after := time.Unix(1_700_000_000, 0), time.Unix(1_700_000_010, 0)
	write := func(name, line string, stamp time.Time) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(line+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	const stored = `{"src":"speech","t":-1,"id":"utt-001","payload":{"text":"Hello","annotation":"keep"}}`
	write(session.TimelineFile, stored, before)
	for _, tc := range []struct{ record, command string }{
		{`{"t0":-1,"t1":0,"id":"utt-001","text":"Hello"}`, "merge"},
		{`{"t0":-1,"t1":-1,"id":"utt-001","text":"Hello"}`, "report"},
		{`{"t0":-1,"t1":-2,"id":"utt-001","text":"Hello"}`, "report"},
		{"", "report"}, // an empty stream cannot replace a standalone timeline
	} {
		write(session.TranscriptFile, tc.record, after)
		code, out, msg := runStatusCommand(t, "status", "-session", dir)
		if code != 0 || !strings.Contains(out, " "+tc.command+" -session ") {
			t.Errorf("for %q want %s, got exit %d, %q, %q", tc.record, tc.command, code, out, msg)
		}
	}
}

func TestStatusIsReadableWithoutDecoration(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("LC_ALL", "C")
	t.Setenv("COLUMNS", "40")
	dir := manifestOnlySession(t)
	m := session.Manifest{Session: "session-alpha", App: "Testimony\n\033demo", Participant: "P1"}
	if err := session.SaveManifest(dir, m); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"status", "-session", dir}, {"status", "-session", dir, "--no-color"}} {
		code, out, msg := runStatusCommand(t, args...)
		if code != 0 || msg != "" || !strings.Contains(out, "Testimonydemo / P1") || strings.Contains(out, "\033") {
			t.Errorf("plain output: %d %.110s %q", code, msg, out)
		}
		for _, line := range strings.Split(out, "\n") {
			if !strings.HasPrefix(line, "  Run ") && len(line) > 40 {
				t.Errorf("summary exceeds 40 columns: %q", line)
			}
		}
	}
}

func TestStatusRequiresVisibleSessionName(t *testing.T) {
	dir := manifestOnlySession(t)
	for _, name := range []string{"\u200b", " \t\u200b ", "\ufeff"} {
		if err := session.SaveManifest(dir, session.Manifest{Session: name}); err != nil {
			t.Fatal(err)
		}
		code, out, msg := runStatusCommand(t, "status", "-session", dir)
		if code != 1 || out != "" || !strings.Contains(msg, "missing session name") {
			t.Errorf("name %q: exit %d, stdout %q, stderr %q", name, code, out, msg)
		}
	}
}

func TestStatusCannotHideSessionReadErrors(t *testing.T) {
	dir := manifestOnlySession(t)
	lock, err := session.LockPipeline(dir)
	if err != nil {
		t.Fatal(err)
	}
	code, out, msg := runStatusCommand(t, "status", "-session", dir)
	lock.Close()
	if code != 1 || out != "" || !strings.Contains(msg, "busy") {
		t.Errorf("busy session %d %q %q", code, out, msg)
	}
	for _, file := range []string{session.FindingsFile, session.TestsFile, session.RefsFile} {
		p := filepath.Join(dir, file)
		if err := os.WriteFile(p, []byte("{}\nbroken"), 0600); err != nil {
			t.Fatal(err)
		}
		code, out, msg = runStatusCommand(t, "status", "-session", dir)
		if code != 1 || out != "" || !strings.Contains(msg, file) {
			t.Errorf("invalid %s: %d %q %q", file, code, out, msg)
		}
		if err := os.Remove(p); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBareRedirectAndGuidedInputAreExplicit(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if _, err := w.WriteString("c\ny\n"); err != nil {
		t.Fatal(err)
	}
	w.Close()
	prev := os.Stdin
	os.Stdin = r
	t.Cleanup(func() { os.Stdin = prev })
	chdir(t, manifestOnlySession(t))
	code, out, msg := runStatusCommand(t)
	if code != 2 || out != "" || msg != (terminalView{}).help() {
		t.Errorf("redirected bare invocation: %d %q %.110s", code, out, msg)
	}
	code, out, msg = runStatusCommand(t, "review", "-guided")
	if code != 2 || out != "" || !strings.Contains(msg, "terminal") {
		t.Errorf("guided input: %d %q %.110s", code, out, msg)
	}
	var buf [1]byte
	if n, err := r.Read(buf[:]); n != 1 || err != nil || buf[0] != 'c' {
		t.Errorf("read piped answers: %d %v", n, err)
	}
}

func TestStatusCommandSurvivesUnprintablePaths(t *testing.T) {
	chdir(t, t.TempDir())
	const program = "./Alice's\tlocal command\n"
	if err := os.WriteFile(program, []byte("#!/bin/sh\nprintf '%s\\000' \"$0\" \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	prev := os.Args
	os.Args = []string{program}
	t.Cleanup(func() { os.Args = prev })
	s, err := sample.Create("Study\t1")
	if err != nil {
		t.Fatal(err)
	}
	const dir = "Alice's study\n"
	if err := os.Rename(s.Dir, dir); err != nil {
		t.Fatal(err)
	}
	code, out, msg := runStatusCommand(t, "status", "-session", dir)
	_, line, ok := strings.Cut(out, "  Run ")
	cmd := strings.TrimSuffix(line, "\n")
	if code != 0 || msg != "" || !ok || session.SafeText(cmd) != cmd {
		t.Fatalf("status %d: %q %q", code, out, msg)
	}
	got, err := exec.Command("/bin/sh", "-c", cmd).CombinedOutput()
	want := strings.Join([]string{program, "review", "-guided", "-session", dir, ""}, "\x00")
	if err != nil || string(got) != want {
		t.Errorf("copied command produced %q (%v), want %q", got, err, want)
	}
}

func TestGuidedReviewRefusesDirectFlagsBeforeUsingTerminal(t *testing.T) {
	for _, args := range [][]string{
		{"-finding", "F-001", "-verdict", "confirmed"},
		{"-kind", "tests", "-test", "T-001", "-decision", "accepted"},
		{"-kind", "refs", "-ref", "R-001", "-decision", "rejected"},
		{"-kind", "tests", "-edit", "-"},
	} {
		code, out, msg := runStatusCommand(t, append([]string{"review", "-guided"}, args...)...)
		if code != 2 || out != "" || !strings.Contains(msg, "direct decision flags") {
			t.Errorf("%v: %d %q %q", args, code, out, msg)
		}
	}
}

func TestStatusExposesNewFlagsInHelp(t *testing.T) {
	checkTopic(t, "status", "-session", "-no-color", "Omit -session")
	checkTopic(t, "review", "-guided", "findings", "tests", "refs")
}

func TestStatusBoundsDecorativeContext(t *testing.T) {
	dir := manifestOnlySession(t)
	m := session.Manifest{Session: "sample-001", App: strings.Repeat("session ", 20) + "a", Participant: "P1"}
	if err := session.SaveManifest(dir, m); err != nil {
		t.Fatal(err)
	}
	for _, width := range []string{"40", "52"} {
		t.Setenv("COLUMNS", width)
		t.Setenv("LC_ALL", "C")
		code, out, msg := runStatusCommand(t, "status", "-session", dir)
		if code != 0 || msg != "" || !strings.Contains(out, "session ") || !strings.Contains(out, "... / P1") {
			t.Fatalf("context: %d %q %q", code, out, msg)
		}
		for _, line := range strings.Split(out, "\n") {
			if !strings.HasPrefix(line, "  Run ") && ((width == "40" && len(line) > 40) || len(line) > 52) {
				t.Errorf("summary exceeds %s columns: %q", width, line)
			}
		}
	}
}

func TestStartCommandsIncludeRootWhenHomeUnavailable(t *testing.T) {
	prev := os.Args
	os.Args = []string{"testimony"}
	t.Cleanup(func() { os.Args = prev })
	for _, tc := range []struct{ home, suffix string }{
		{"", " -out ./sessions"},
		{"relative", " -out ./sessions"},
		{t.TempDir(), ""},
	} {
		t.Setenv("HOME", tc.home)
		out := outputView(false, true).start()
		for _, want := range []string{"testimony sample" + tc.suffix, "testimony open" + tc.suffix, "testimony --help"} {
			if !strings.Contains(out, want+"\n") {
				t.Errorf("missing %q in %q", want, out)
			}
		}
	}
}

func TestBareTerminalChoosesCurrentSessionOnly(t *testing.T) {
	t.Setenv("NO_COLOR", "1") // the wanted text is matched without styling
	parent := manifestOnlySession(t)
	child := filepath.Join(parent, "child")
	if err := os.Mkdir(child, 0o700); err != nil {
		t.Fatal(err)
	}
	chdir(t, child)
	prev := os.Args
	os.Args = []string{"testimony"}
	t.Cleanup(func() { os.Args = prev })
	for _, tc := range []struct {
		manifest string
		code     int
		want     string
	}{
		{"", 0, "  Run testimony sample"},
		{`{"name":"browser"}`, 0, "  Run testimony sample"},
		{"broken", 1, "parse manifest"},
		{`{"session":"sample-001"}`, 0, "  Run testimony transcribe --help"},
	} {
		if tc.manifest != "" {
			if err := os.WriteFile(session.ManifestFile, []byte(tc.manifest), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		var out string
		var code int
		msg := captureStderr(t, func() {
			out = captureStdout(t, func() { code = outputView(true, false).open() })
		})
		if code != tc.code || !strings.Contains(out+msg, tc.want) || (code == 0 && msg != "") || (code == 1 && out != "") {
			t.Errorf("manifest %q: %d %q %q", tc.manifest, code, out, msg)
		}
		if strings.Contains(out, "Run testimony sample") && (!strings.Contains(out, "testimony open") || !strings.Contains(out, "testimony --help")) {
			t.Error("missing other entry points")
		}
		files, err := os.ReadDir(".")
		if err != nil || len(files) > 1 || (tc.manifest == "" && len(files) > 0) {
			t.Errorf("start view wrote files: %v %v", files, err)
		}
	}
}

func TestStatusChecksInputsBeforeSuggestingMerge(t *testing.T) {
	for _, tc := range []struct {
		file, raw, want string
	}{
		{session.InteractionsFile, "broken\n", "interactions.jsonl:1"},
		{session.InteractionsFile, "{\"t\":1000,\"kind\":\"click\"}\n", "t0_epoch_ms"},
		{session.TranscriptFile, "{\"text\":\"hello\"}\n", "missing t0"},
		{session.TranscriptFile, "{\"t0\":1,\"t1\":1e300}\n", "t1"},
		{session.AudioOffsetFile, "broken\n", "audio.offset.json"},
	} {
		dir := manifestOnlySession(t)
		if tc.file == session.AudioOffsetFile {
			if err := os.WriteFile(filepath.Join(dir, session.AudioFile), []byte("audio"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(filepath.Join(dir, tc.file), []byte(tc.raw), 0o600); err != nil {
			t.Fatal(err)
		}
		code, out, msg := runStatusCommand(t, "status", "-session", dir)
		if code != 1 || out != "" || !strings.Contains(msg, tc.want) {
			t.Errorf("%s: %d %q %q", tc.want, code, out, msg)
		}
		if _, err := os.Lstat(filepath.Join(dir, session.TimelineFile)); !os.IsNotExist(err) {
			t.Fatalf("status wrote a timeline: %v", err)
		}
	}
}

func TestStatusRejectsConflictingMergeIDs(t *testing.T) {
	dir := manifestOnlySession(t)
	if err := session.SaveManifest(dir, session.Manifest{Session: "test", T0EpochMS: 1000}); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		session.TranscriptFile:   "{\"id\":\"ev-001\",\"t0\":0,\"text\":\"hello\"}\n",
		session.InteractionsFile: "{\"t\":1001,\"kind\":\"click\"}\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	code, out, msg := runStatusCommand(t, "status", "-session", dir)
	if code != 1 || out != "" || !strings.Contains(msg, "collides") {
		t.Errorf("conflicting ids: %d %q %q", code, out, msg)
	}
}

func TestStatusChecksMergedSize(t *testing.T) {
	dir := manifestOnlySession(t)
	u := timeline.Utterance{ID: "utt-001", T0: -123.45, T1: -123.45, Text: "x"}
	n, err := session.EncodedLen(timeline.SpeechEntry(u))
	if err != nil {
		t.Fatal(err)
	}
	// The input fits. Wrapping the speech for the timeline adds one byte
	// beyond the line limit, so the next merge cannot succeed.
	u.Text = strings.Repeat("x", session.MaxJSONLLine-n+2)
	if err := session.WriteJSONL(filepath.Join(dir, session.TranscriptFile), []timeline.Utterance{u}); err != nil {
		t.Fatal(err)
	}
	code, out, msg := runStatusCommand(t, "status", "-session", dir)
	if code != 1 || out != "" || !strings.Contains(msg, "line limit") {
		t.Fatalf("unusable merge suggestion: %d %q %q", code, out, msg)
	}
}

func TestStatusColorRequiresAnEnabledTerminal(t *testing.T) {
	t.Setenv("LC_ALL", "en_GB.UTF-8")
	for _, tc := range []struct {
		term, env          string
		tty, noColor, want bool
	}{
		{"xterm", "", true, false, true},
		{"xterm", "", true, true, false},
		{"xterm", "1", true, false, false},
		{"dumb", "", true, false, false},
		{"xterm", "", false, false, false},
	} {
		t.Setenv("TERM", tc.term)
		t.Setenv("NO_COLOR", tc.env)
		view := outputView(tc.tty, tc.noColor)
		got := view.run("testimony sample")
		if tc.want {
			if got != "\n  \x1b[1mRun\x1b[0m \x1b[36mtestimony sample\x1b[0m\n" {
				t.Errorf("color on %+v: %q", tc, got)
			}
		} else if got != "\n  Run testimony sample\n" {
			t.Errorf("plain on %+v: %q", tc, got)
		}
	}
}

func TestStatusRefusesProposalsFromAnotherSession(t *testing.T) {
	root := t.TempDir()
	first, err := sample.Create(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{session.TestsFile, session.RefsFile} {
		t.Run(name, func(t *testing.T) {
			second, err := sample.Create(root)
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(first.Dir, name))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(second.Dir, name), data, 0o600); err != nil {
				t.Fatal(err)
			}
			code, out, msg := runStatusCommand(t, "status", "-session", second.Dir)
			if code != 1 || out != "" || !strings.Contains(msg, name) || !strings.Contains(msg, filepath.Base(first.Dir)) {
				t.Fatalf("status on mixed sessions: %d, stdout %q, stderr %q", code, out, msg)
			}
		})
	}
}

func TestStatusChecksBlockedDestinations(t *testing.T) {
	for _, tc := range []struct{ command, destination, input string }{
		{"report", session.ReportFile, session.TimelineFile},
		{"merge", session.TimelineFile, session.TranscriptFile},
	} {
		t.Run(tc.command, func(t *testing.T) {
			dir := miniSession(t)
			if tc.command == "merge" {
				if err := os.WriteFile(filepath.Join(dir, session.TranscriptFile), []byte(`{"id":"utt-001","t0":1,"t1":2,"text":"Hello"}`), 0600); err != nil {
					t.Fatal(err)
				}
				// The edit must be visibly newer even on coarse clocks.
				at := time.Now().Add(-time.Minute)
				if err := os.Chtimes(filepath.Join(dir, session.TimelineFile), at, at); err != nil {
					t.Fatal(err)
				}
			}
			path := filepath.Join(dir, tc.destination)
			if tc.command == "report" {
				if err := os.WriteFile(path, []byte("prior report"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Chmod(path, 0400); err != nil {
				t.Fatal(err)
			}
			initial, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			code, out, msg := runStatusCommand(t, "status", "-session", dir)
			if code != 0 || msg != "" || strings.Contains(out, "  Run ") || !strings.Contains(out, tc.destination) || !strings.Contains(out, "write access") {
				t.Errorf("status offers blocked output: %d, %q, %q", code, out, msg)
			}
			for _, line := range strings.Split(out, "\n") {
				if len(line) > 40 {
					t.Errorf("summary exceeds 40 columns: %q", line)
				}
			}
			if err := os.WriteFile(filepath.Join(dir, tc.input), []byte("broken row"), 0600); err != nil {
				t.Fatal(err)
			}
			code, out, msg = runStatusCommand(t, tc.command, "-session", dir)
			if code != 1 || out != "" || !strings.Contains(msg, tc.destination) || !strings.Contains(msg, "read-only") {
				t.Errorf("did not check output before decoding evidence: %d, %q, %q", code, out, msg)
			}
			if got, err := os.ReadFile(path); err != nil || string(got) != string(initial) {
				t.Errorf("%s changed: %v", tc.destination, err)
			}
		})
	}
}

func TestReportRefusesActiveMerge(t *testing.T) {
	dir := miniSession(t)
	lock, err := session.LockPipeline(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	code, out, msg := runStatusCommand(t, "report", "-session", dir)
	if code != 1 || out != "" || !strings.Contains(msg, "busy") || session.HasFile(dir, session.ReportFile) {
		t.Fatalf("reported a session while evidence was changing: %d, %q, %q", code, out, msg)
	}
}

func TestStatusChecksSessionDirectory(t *testing.T) {
	for _, tc := range []struct {
		command, destination string
		existing             bool
	}{
		{"report", session.ReportFile, false},
		{"report", session.ReportFile, true},
		{"merge", session.TimelineFile, false},
	} {
		t.Run(tc.command, func(t *testing.T) {
			dir := manifestOnlySession(t)
			if err := os.WriteFile(filepath.Join(dir, session.TranscriptFile), []byte(`{"id":"utt-001","t0":1,"t1":2,"text":"Hello"}`), 0600); err != nil {
				t.Fatal(err)
			}
			if tc.command == "report" {
				if code, _, msg := runStatusCommand(t, "merge", "-session", dir); code != 0 {
					t.Fatal(msg)
				}
			}
			if tc.existing {
				if err := os.WriteFile(filepath.Join(dir, tc.destination), []byte("prior"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Chmod(dir, 0555); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := os.Chmod(dir, 0700); err != nil {
					t.Error(err)
				}
			})
			code, out, msg := runStatusCommand(t, "status", "-session", dir)
			if code != 0 || msg != "" || strings.Contains(out, "  Run ") || !strings.Contains(out, "write access") || !strings.Contains(out, tc.destination) {
				t.Errorf("status offers blocked output: %d, %q, %q", code, out, msg)
			}
			if _, err := session.CheckOutput(filepath.Join(dir, tc.destination)); err == nil {
				t.Error("preflight missed a read-only folder")
			}
			if err := os.Chmod(dir, 0700); err != nil {
				t.Fatal(err)
			}
			code, out, msg = runStatusCommand(t, "status", "-session", dir)
			if code != 0 || msg != "" || !strings.Contains(out, "  Run ") || !strings.Contains(out, " "+tc.command+" -session ") {
				t.Errorf("status after restoring access: %d, %q, %q", code, out, msg)
			}
		})
	}
}

func TestStatusChecksTranscriptDestination(t *testing.T) {
	dir := manifestOnlySession(t)
	if err := os.WriteFile(filepath.Join(dir, session.AudioFile), []byte("audio"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, session.TranscriptFile), nil, 0400); err != nil {
		t.Fatal(err)
	}
	code, out, msg := runStatusCommand(t, "status", "-session", dir)
	if code != 0 || msg != "" || strings.Contains(out, "  Run ") || !strings.Contains(out, "write access") || !strings.Contains(out, session.TranscriptFile) {
		t.Errorf("status offers blocked transcription: %d, %q, %q", code, out, msg)
	}
	if err := os.Chmod(filepath.Join(dir, session.TranscriptFile), 0600); err != nil {
		t.Fatal(err)
	}
	code, out, msg = runStatusCommand(t, "status", "-session", dir)
	if code != 0 || msg != "" || !strings.Contains(out, " transcribe -session ") {
		t.Errorf("status after restoring access: %d, %q, %q", code, out, msg)
	}
}
