package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/session"
)

func TestVersionAndHelpShortcuts(t *testing.T) {
	for _, option := range []string{"-version", "--version", "-help", "--help", "-h"} {
		var out string
		var code int
		msg := captureStderr(t, func() {
			out = captureStdout(t, func() { code = Run([]string{option}) })
		})
		want := terminalView{}.help()
		if strings.HasSuffix(option, "version") {
			want = "testimony " + Version + "\n"
		}
		if code != 0 || out != want || msg != "" {
			t.Errorf("%s: exit %d, stdout %.50q, stderr %.50q", option, code, out, msg)
		}
	}
}

func TestHelpCommandIsReadOnly(t *testing.T) {
	chdir(t, t.TempDir())
	t.Setenv("HOME", "")
	t.Setenv("PATH", "")
	for _, tc := range []struct{ cmd, flag string }{
		{"sample", "-out"}, {"ui", "-no-open"}, {"record", "-task"}, {"demo", "-addr"}, {"transcribe", "-audio"},
		{"import", "-cast"}, {"merge", "-session"}, {"report", "-window"}, {"analyze", "-ingest"},
		{"draft-tests", "-render"}, {"map", "-repo"}, {"review", "-verdict"}, {"version", "--version"},
	} {
		var code int
		var out string
		msg := captureStderr(t, func() {
			out = captureStdout(t, func() { code = Run([]string{"help", tc.cmd}) })
		})
		if code != 0 || msg != "" || !strings.Contains(out, "testimony "+tc.cmd) || !strings.Contains(out, tc.flag) {
			t.Errorf("help %s: exit %d, stdout %.80q, stderr %.100q", tc.cmd, code, out, msg)
		}
	}
	for _, args := range [][]string{{"help", "sample", "-out", "trial"}, {"--version", "junk"}, {"help", "missing"}} {
		var code int
		msg := captureStderr(t, func() { code = Run(args) })
		if code != 2 || msg == "" {
			t.Errorf("%v: got %d, %q", args, code, msg)
		}
	}
	if files, err := os.ReadDir("."); err != nil || len(files) != 0 {
		t.Fatalf("help created files: %v, %v", files, err)
	}
}

func TestHelpLeadsWithOfflineSample(t *testing.T) {
	_, out, _ := runStatusCommand(t, "--help")
	if !strings.Contains(out, "  sample ") || strings.Index(out, "  sample ") > strings.Index(out, "  record ") {
		t.Error("sample must be visible before capture commands")
	}
	for i, line := range strings.Split(out, "\n") {
		if n := len([]rune(line)); n > 72 {
			t.Errorf("line %d of help runs to %d columns", i+1, n)
		}
	}
}

func TestSampleCommandsHandleLeadingDash(t *testing.T) {
	chdir(t, t.TempDir())
	out := captureStdout(t, func() {
		if code := Run([]string{"sample", "-out=-trial"}); code != 0 {
			t.Errorf("sample returned %d", code)
		}
	})
	if !strings.Contains(out, "cat ./-trial/") || !strings.Contains(out, "-session ./-trial/") || !strings.Contains(out, " open -out ./-trial\n") {
		t.Fatalf("command treats the directory as a flag: %q", out)
	}
}

func TestSampleUsesInvokedCommand(t *testing.T) {
	chdir(t, "../..")
	root := t.TempDir()
	original := os.Args
	defer func() { os.Args = original }()
	for _, tc := range []struct{ program, want string }{
		{"testimony", "testimony"},
		{"./testimony", "./testimony"},
		{"Alice's tools/testimony", session.ShellPath("Alice's tools/testimony")},
		{"tmp/go-build123/b001/exe/testimony", "go run ./cmd/testimony"},
		{"cache/af/af" + strings.Repeat("0", 62) + "-d/testimony", "go run ./cmd/testimony"},
		{"bin/tools-d/testimony", "bin/tools-d/testimony"},
	} {
		os.Args = []string{tc.program, "sample", "-out", root}
		out := captureStdout(t, func() {
			if code := Run(os.Args[1:]); code != 0 {
				t.Fatalf("sample exited %d", code)
			}
		})
		if !strings.Contains(out, "\n  "+tc.want+" open -out "+session.ShellPath(root)+"\n") ||
			!strings.Contains(out, "\n  "+tc.want+" draft tests -render -session ") {
			t.Errorf("invocation %q gets the wrong follow-up: %q", tc.program, out)
		}
	}
}

func TestSampleRunFromCommandPackage(t *testing.T) {
	pkg := filepath.Join(t.TempDir(), "cmd", "testimony")
	if err := os.MkdirAll(pkg, 0o700); err != nil {
		t.Fatal(err)
	}
	chdir(t, pkg)
	original := os.Args
	defer func() { os.Args = original }()
	os.Args = []string{"tmp/go-build123/b001/exe/testimony", "sample"}
	if got := sampleRenderCommand("sessions/sample-1"); got != "go run . draft tests -render -session sessions/sample-1" {
		t.Errorf("from cmd/testimony got %q", got)
	}
	if got := sampleRenderCommand(""); !strings.Contains(got, ` run . draft tests -render -session "$PWD"`) {
		t.Errorf("from the sample directory got %q", got)
	}
}

func TestGoRunFromInsideCheckout(t *testing.T) {
	original := os.Args
	t.Cleanup(func() { os.Args = original })
	os.Args = []string{"tmp/go-build123/b001/exe/testimony"}
	for _, tc := range []struct{ dir, pkg string }{
		{"../..", "./cmd/testimony"},
		{"../../cmd", "./testimony"},
		{".", "../../cmd/testimony"},
	} {
		t.Run(tc.dir, func(t *testing.T) {
			chdir(t, tc.dir)
			want := "go run " + tc.pkg
			if got := followUpCommand(false); got != want {
				t.Errorf("from %s got %q, want %q", tc.dir, got, want)
			}
			if got := followUpCommand(true); !strings.HasSuffix(got, " run "+tc.pkg) {
				t.Errorf("from a sample directory got %q", got)
			}
		})
	}
}

func TestFollowUpUsesExactExecutableWithUnprintablePath(t *testing.T) {
	chdir(t, t.TempDir())
	original := os.Args
	defer func() { os.Args = original }()
	for _, path := range []string{"Alice's\ttools/testimony", "tools/testimony\n"} {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("#!/bin/sh\nprintf '%s:%s' \"$0\" \"$1\"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		os.Args = []string{path, "sample"}
		command := followUpCommand(false)
		if session.SafeText(command) != command {
			t.Fatalf("unsafe display of %q", path)
		}
		out, err := exec.Command("/bin/sh", "-c", command+" version").CombinedOutput()
		if err != nil || string(out) != path+":version" {
			t.Errorf("follow-up for %q: %v, output %q", path, err, out)
		}
	}
}

func TestSampleWithUnprintableParent(t *testing.T) {
	chdir(t, t.TempDir())
	original := os.Args
	defer func() { os.Args = original }()
	os.Args = []string{"tmp/go-build123/b001/exe/testimony", "sample"}
	const root = "Alice\ttrials"
	out := captureStdout(t, func() {
		if code := Run([]string{"sample", "-out", root}); code != 0 {
			t.Fatalf("sample exited %d", code)
		}
	})
	dirs, err := os.ReadDir(root)
	if err != nil || len(dirs) != 1 {
		t.Fatalf("sample directory: %v, %v", dirs, err)
	}
	if strings.Contains(out, "SESSION_DIR") || strings.Contains(out, root) ||
		!strings.Contains(out, dirs[0].Name()) || !strings.Contains(out, "cat report.md") ||
		!strings.Contains(out, "go -C ") || !strings.Contains(out, ` open -out "$PWD/.."`+"\n") {
		t.Fatalf("missing usable instructions: %q", out)
	}
}

func TestSampleParentThroughLink(t *testing.T) {
	chdir(t, t.TempDir())
	if err := os.MkdirAll("real/child", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real/child", "link"); err != nil {
		t.Fatal(err)
	}
	out := captureStdout(t, func() {
		if code := Run([]string{"sample", "-out", "link/../"}); code != 0 {
			t.Errorf("sample exited %d", code)
		}
	})
	reports, err := filepath.Glob("real/sample-*/report.md")
	if err != nil || len(reports) != 1 || !strings.Contains(out, reports[0]) {
		t.Fatalf("report missing from requested parent: %v, %v", reports, err)
	}
}

func TestReportUsesSelectedSessionThroughLink(t *testing.T) {
	dir := miniSession(t)
	child := filepath.Join(dir, "child")
	if err := os.Mkdir(child, 0o700); err != nil {
		t.Fatal(err)
	}
	chdir(t, t.TempDir())
	if err := os.Symlink(child, "link"); err != nil {
		t.Fatal(err)
	}
	if code := Run([]string{"report", "-session", "link/.."}); code != 0 {
		t.Fatalf("report exited %d", code)
	}
	if _, err := os.Stat(filepath.Join(dir, session.ReportFile)); err != nil {
		t.Fatal(err)
	}
}

func TestSampleWorksOfflineAndPreservesPriorRuns(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", "")
	chdir(t, t.TempDir())
	root := filepath.Join(home, "Testimony", "sessions")
	var first string
	for run := 1; run <= 2; run++ {
		code := -1
		var out string
		msg := captureStderr(t, func() {
			out = captureStdout(t, func() { code = Run([]string{"sample"}) })
		})
		if code != 0 || msg != "" {
			t.Fatalf("sample run %d: exit %d, stderr %.80q", run, code, msg)
		}
		children, err := os.ReadDir(root)
		if err != nil || len(children) != run {
			t.Fatalf("found %d sample directories: %v", len(children), err)
		}
		var dir string
		for _, child := range children {
			path := filepath.Join(root, child.Name())
			if path != first {
				dir = path
			}
		}
		if dir == "" || !strings.HasPrefix(filepath.Base(dir), "sample-") {
			t.Fatal("missing fresh sample")
		}
		manifest, err := session.LoadManifest(dir)
		if err != nil || manifest.Session != filepath.Base(dir) {
			t.Fatalf("sample identity: %q, %v", manifest.Session, err)
		}
		entries, err := session.ReadJSONL[json.RawMessage](filepath.Join(dir, session.TimelineFile))
		if err != nil || len(entries) != 20 {
			t.Fatalf("timeline has %d entries: %v", len(entries), err)
		}
		path := filepath.Join(dir, session.ReportFile)
		report, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(report), "### Confirmed (1)") || !strings.Contains(string(report), "data-testid=save-btn") ||
			!strings.Contains(string(report), "[Audio](audio.wav)") || !strings.Contains(string(report), "[Screen recording](screen.webm)") {
			t.Fatalf("missing sample evidence in report: %v", err)
		}
		if !strings.Contains(out, "search for "+filepath.Base(dir)) || !strings.Contains(out, "Watch screen") {
			t.Fatalf("no way to find the narrated copy in a mixed library: %q", out)
		}
		if !strings.Contains(out, session.ShellPath(path)) || !strings.Contains(out, "10 utterances") || !strings.Contains(out, "10 events") {
			t.Fatalf("missing report location or counts: %q", out)
		}
		for _, check := range []struct{ cmd, file string }{{"draft-tests", session.TestsFile}, {"map", session.RefsFile}} {
			type row struct{ Session, Kind string }
			records, err := session.ReadJSONL[row](filepath.Join(dir, check.file))
			if err != nil || len(records) == 0 {
				t.Fatalf("%s: %v", check.file, err)
			}
			for _, r := range records {
				if r.Kind != "decision" && r.Session != manifest.Session {
					t.Fatalf("wrong session in %s", check.file)
				}
			}
			result := captureStdout(t, func() { code = Run([]string{check.cmd, "-session", dir, "-render"}) })
			if code != 0 || !strings.Contains(result, manifest.Session) {
				t.Fatalf("%s -render returned %d or wrong session", check.cmd, code)
			}
		}
		if run == 1 {
			first = dir
			if err := os.WriteFile(path, []byte("local notes"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	if b, err := os.ReadFile(filepath.Join(first, session.ReportFile)); err != nil || string(b) != "local notes" {
		t.Fatal("sample replaced an earlier report")
	}
}

func TestUIUsageBeforeStartup(t *testing.T) {
	t.Setenv("HOME", "")
	chdir(t, t.TempDir())
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"ui"}, "-out is required"},
		{[]string{"ui", "-out", ""}, "-out must not be empty"},
		{[]string{"ui", "-out", "library", "-language", " "}, "must not be empty"},
		{[]string{"ui", "-out", "library", "-model", ""}, "must not be empty"},
		{[]string{"ui", "-out", "library", "extra"}, "unexpected argument"},
	} {
		var code int
		got := captureStderr(t, func() { code = Run(tc.args) })
		if code != 2 || !strings.Contains(got, tc.want) {
			t.Errorf("%q: exit %d, stderr %.90q", tc.args, code, got)
		}
	}
	if files, err := os.ReadDir("."); err != nil || len(files) > 0 {
		t.Fatalf("invalid ui command created files: %v, %v", files, err)
	}
}

func TestSampleOutputRootAndUsage(t *testing.T) {
	t.Setenv("HOME", "")
	chdir(t, t.TempDir())
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"sample"}, "-out is required"},
		{[]string{"sample", "-out", ""}, "-out must not be empty"},
		{[]string{"sample", "-out", "trial", "extra"}, "unexpected argument"},
		{[]string{"sample", "-session", "."}, "flag provided but not defined"},
	} {
		var code int
		errout := captureStderr(t, func() { code = Run(tc.args) })
		if code != 2 || !strings.Contains(errout, tc.want) {
			t.Errorf("%v: exit %d, stderr %.90q", tc.args, code, errout)
		}
	}
	if files, err := os.ReadDir("."); err != nil || len(files) != 0 {
		t.Fatalf("invalid sample created files: %v, %v", files, err)
	}
	const root = "Alice's trials"
	var code int
	out := captureStdout(t, func() { code = Run([]string{"sample", "-out", root}) })
	if code != 0 {
		t.Fatalf("sample with custom root: exit %d", code)
	}
	dirs, err := os.ReadDir(root)
	if err != nil || len(dirs) != 1 {
		t.Fatalf("sample directories: %v, %v", dirs, err)
	}
	dir := filepath.Join(root, dirs[0].Name())
	if !strings.Contains(out, "cat "+session.ShellPath(filepath.Join(dir, session.ReportFile))) || !strings.Contains(out, " draft tests -render -session "+session.ShellPath(dir)) {
		t.Fatalf("missing copyable commands: %q", out)
	}
}

func TestReportMissingTimelineGivesRunnableHint(t *testing.T) {
	chdir(t, t.TempDir())
	const dir = "Alice's session"
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := session.SaveManifest(dir, session.Manifest{Session: dir}); err != nil {
		t.Fatal(err)
	}
	run := func() string {
		var code int
		msg := captureStderr(t, func() { code = Run([]string{"report", "-session", dir}) })
		if code != 1 {
			t.Errorf("report returned %d, want 1", code)
		}
		return msg
	}
	if msg := run(); !strings.Contains(msg, "testimony merge -session "+session.ShellPath(dir)) {
		t.Errorf("missing timeline needs a complete merge command, got %q", msg)
	}
	if err := os.WriteFile(filepath.Join(dir, session.TimelineFile), []byte("malformed\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if msg := run(); strings.Contains(msg, "testimony merge") || !strings.Contains(msg, "timeline.jsonl:1") {
		t.Errorf("bad timeline needs a line number without a missing-file hint, got %q", msg)
	}
}

func TestCorruptInferredManifestStopsWrites(t *testing.T) {
	for _, cmd := range []string{"review", "analyze"} {
		t.Run(cmd, func(t *testing.T) {
			dir := miniSession(t)
			args := []string{"analyze", "-ingest", miniAnswer(t, dir)}
			findings := filepath.Join(dir, session.FindingsFile)
			if cmd == "review" {
				if err := os.WriteFile(findings, []byte(`{"id":"F-001","t":0,"type":"bug","quote":"hi","status":"unverified"}`+"\n"), 0o600); err != nil {
					t.Fatal(err)
				}
				args = []string{"review", "-finding", "F-001", "-verdict", "confirmed"}
			}
			prior, _ := os.ReadFile(findings)
			if err := os.WriteFile(filepath.Join(dir, session.ManifestFile), []byte("{"), 0o600); err != nil {
				t.Fatal(err)
			}
			chdir(t, dir)
			var code int
			msg := captureStderr(t, func() { code = Run(args) })
			if code != 1 || !strings.Contains(msg, "inferred") || !strings.Contains(msg, "parse manifest") {
				t.Errorf("corrupt manifest: exit %d, stderr %q", code, msg)
			}
			after, err := os.ReadFile(findings)
			if string(after) != string(prior) || (cmd == "analyze" && !os.IsNotExist(err)) {
				t.Errorf("%s changed findings despite unreadable manifest", cmd)
			}
		})
	}
}

func TestFailedConfirmationReportsSavedWork(t *testing.T) {
	dir, castFile := castSession(t)
	readOnly, err := os.Open(filepath.Join(dir, session.ManifestFile))
	if err != nil {
		t.Fatal(err)
	}
	defer readOnly.Close()
	old := os.Stdout
	os.Stdout = readOnly
	defer func() { os.Stdout = old }()
	check := func(cmd, file string, code int, msg string) {
		t.Helper()
		if code != 1 || !strings.Contains(msg, "stdout") || (!strings.Contains(msg, file) && !strings.Contains(msg, session.ShellPath(file))) {
			t.Errorf("%s lost its confirmation: exit %d, stderr %q", cmd, code, msg)
		}
		if info, err := os.Stat(file); err != nil || info.Size() == 0 {
			t.Errorf("%s did not save the output: %v", cmd, err)
		}
	}
	for _, tc := range []struct {
		args []string
		file string
	}{
		{[]string{"import", "-session", dir, "-cast", castFile}, session.InteractionsFile},
		{[]string{"merge", "-session", dir}, session.TimelineFile},
		{[]string{"report", "-session", dir}, session.ReportFile},
	} {
		var code int
		msg := captureStderr(t, func() { code = Run(tc.args) })
		check(tc.args[0], filepath.Join(dir, tc.file), code, msg)
	}
	for _, tc := range ingestFixtures(t) {
		code, msg := tc.ingest(t, tc.answer)
		check(tc.cmd, filepath.Join(tc.dir, tc.target), code, msg)
	}
	root := t.TempDir()
	var code int
	msg := captureStderr(t, func() { code = Run([]string{"sample", "-out", root}) })
	dirs, err := os.ReadDir(root)
	if err != nil || len(dirs) != 1 {
		t.Fatalf("expected one saved sample, got %v, %v", dirs, err)
	}
	check("sample", filepath.Join(root, dirs[0].Name(), session.ReportFile), code, msg)
}
