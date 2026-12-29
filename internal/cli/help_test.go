package cli

import (
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/sample"
)

func TestCompactHelp(t *testing.T) {
	chdir(t, t.TempDir())
	t.Setenv("PATH", "")
	t.Setenv("HOME", "")
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("NO_COLOR", "")
	code, out, err := runStatusCommand(t, "--help")
	if code != 0 || err != "" || strings.Contains(out, "\x1b") {
		t.Fatalf("redirected help: status %d, stderr %q, stdout %q", code, err, out)
	}
	if lines := strings.Split(strings.TrimSpace(out), "\n"); len(lines) > 24 {
		t.Errorf("help takes %d rows, want at most 24", len(lines))
	}
	for _, word := range []string{"sample", "status", "record", "transcribe", "import", "merge", "report", "analyze", "review", "--version"} {
		if !strings.Contains(out, "  "+word+" ") && !strings.Contains(out, "  "+word+"\n") {
			t.Errorf("missing command row %q", word)
		}
	}
	if strings.Contains(out, "[-") || strings.Contains(out, "testimony help") || !strings.Contains(out, "testimony record --help") {
		t.Error("overview should direct readers to command help without listing individual flags")
	}
	for _, alias := range []string{"-h", "help", "-help"} {
		if code, text, msg := runStatusCommand(t, alias); code != 0 || text != out || msg != "" {
			t.Errorf("%s: help mismatch, status %d, stderr %q", alias, code, msg)
		}
	}
	if files, err := os.ReadDir("."); err != nil || len(files) != 0 {
		t.Errorf("help changed directory: %v, %v", files, err)
	}
}

func TestCommandHelpToStdout(t *testing.T) {
	chdir(t, t.TempDir())
	t.Setenv("HOME", "")
	t.Setenv("PATH", "")
	for _, name := range []string{"sample", "ui", "status", "record", "demo", "transcribe", "import", "merge", "report", "analyze", "review", "draft-tests", "map", "version"} {
		code, want, msg := runStatusCommand(t, "help", name)
		if code != 0 || msg != "" || want == "" {
			t.Fatalf("help %s: %d, %q, %q", name, code, want, msg)
		}
		code, out, msg := runStatusCommand(t, name, "--help")
		if code != 0 || out != want || msg != "" {
			t.Errorf("%s --help: expected topic help on stdout, got exit %d, stdout %.35q, stderr %.35q", name, code, out, msg)
		}
	}
	if files, err := os.ReadDir("."); err != nil || len(files) != 0 {
		t.Errorf("command help wrote files: %v, %v", files, err)
	}
}

func TestVerbHelp(t *testing.T) {
	chdir(t, t.TempDir())
	t.Setenv("HOME", "")
	t.Setenv("PATH", "")
	_, overview, _ := runStatusCommand(t, "--help")
	for _, tt := range []struct{ command, flag, exclude string }{
		{"open", "-no-open", "-addr"},
		{"record clicks", "-addr", "-participant"},
		{"draft tests", "-render", "-repo"},
		{"map code", "-repo", "-guided"},
		{"review findings", "-verdict", "-decision"},
		{"review tests", "-edit", "-repo"},
		{"review refs", "-ref", "-edit"},
	} {
		if !strings.HasPrefix(tt.command, "review ") && strings.Count(overview, "  "+tt.command+" ") != 1 {
			t.Errorf("missing or duplicate: %s", tt.command)
		}
		cmd := strings.Fields(tt.command)
		code, out, msg := runStatusCommand(t, append(cmd, "--help")...)
		if code != 0 || msg != "" || !strings.Contains(out, "testimony "+tt.command) ||
			!strings.Contains(out, tt.flag) || strings.Contains(out, tt.exclude) {
			t.Errorf("%s: status %d, stdout %.80q, stderr %.80q", tt.command, code, out, msg)
		}
		if code, text, msg := runStatusCommand(t, append([]string{"help"}, cmd...)...); code != 0 || text != out || msg != "" {
			t.Errorf("help %s disagrees with --help", tt.command)
		}
		if strings.HasPrefix(tt.command, "review ") {
			for _, short := range []string{"-h", "-help"} {
				if code, text, msg := runStatusCommand(t, append(cmd, short)...); code != 0 || text != out || msg != "" {
					t.Errorf("%s %s shows different flags", tt.command, short)
				}
			}
		}
	}
	if files, err := os.ReadDir("."); err != nil || len(files) != 0 {
		t.Errorf("topic help wrote files: %v, %v", files, err)
	}
}

func TestVerbDispatch(t *testing.T) {
	s, err := sample.Create(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := s.Dir
	for _, pair := range [][2]string{{"draft tests", "draft-tests"}, {"map code", "map"}} {
		run := func(cmd string) string {
			args := append(strings.Fields(cmd), "-render", "-session", dir)
			code, out, msg := runStatusCommand(t, args...)
			if code != 0 || out == "" || msg != "" {
				t.Errorf("%s: exit %d, stderr %.100q", cmd, code, msg)
			}
			return out
		}
		if run(pair[0]) != run(pair[1]) {
			t.Errorf("render mismatch: %v", pair)
		}
	}
}

func TestVerbRejectsInvalidForms(t *testing.T) {
	chdir(t, t.TempDir())
	t.Setenv("HOME", "")
	for _, line := range []string{
		"record click -out evidence", "record clicks extra -out evidence",
		"record clicks -addr bad -out evidence", "record clicks -demo",
		"open unexpected", "draft", "draft unknown -out test", "map tests",
		"review tests -kind refs", "review refs --kind=refs", "review findings -kind tests",
		"review guesses", "help open -out evidence", "help draft tests -render", "help review test",
		"help sample -out evidence", "help version unexpected", "open -out --help",
	} {
		code, out, msg := runStatusCommand(t, strings.Fields(line)...)
		if code != 2 || out != "" || msg == "" || strings.Contains(msg, "manifest") || strings.Contains(msg, "no session") {
			t.Errorf("%s: exit %d, out %.65q, err %.80q", line, code, out, msg)
		}
	}
	if files, err := os.ReadDir("."); err != nil || len(files) != 0 {
		t.Errorf("unexpected files: %v, %v", files, err)
	}
}

func TestReviewNounsWriteOnlyTheirQueue(t *testing.T) {
	s, err := sample.Create(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	chdir(t, s.Dir)
	for _, tc := range []struct{ args, file string }{
		{"findings -finding F-002 -verdict confirmed", "findings.jsonl"},
		{"tests -test T-001 -decision rejected", "tests.jsonl"},
		{"refs -ref R-001 -decision rejected", "refs.jsonl"},
	} {
		before, err := os.ReadFile(tc.file)
		if err != nil {
			t.Fatal(err)
		}
		code, _, msg := runStatusCommand(t, append([]string{"review"}, strings.Fields(tc.args)...)...)
		after, err := os.ReadFile(tc.file)
		if code != 0 || err != nil || len(after) <= len(before) || !strings.HasPrefix(string(after), string(before)) {
			t.Errorf("review %s: exit %d, err %v, stderr %.80q", tc.args, code, err, msg)
		}
	}
}

func TestReviewQueueMissingFlagValue(t *testing.T) {
	s, err := sample.Create(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	chdir(t, s.Dir)
	for _, name := range []string{"-kind=tests", "--ref", "-verdict"} {
		if err := os.WriteFile(name, []byte(`{"title":"Alice sees the confirmation"}`), 0600); err != nil {
			t.Fatal(err)
		}
		before, err := os.ReadFile("tests.jsonl")
		if err != nil {
			t.Fatal(err)
		}
		code, _, msg := runStatusCommand(t, "review", "tests", "-test", "T-001", "-decision", "edited", "-edit", name)
		after, err := os.ReadFile("tests.jsonl")
		if code != 2 || !strings.Contains(msg, "-edit needs a value") || err != nil || string(after) != string(before) {
			t.Errorf("missing -edit before %s: status %d, changed %t, stderr %.120q", name, code, string(after) != string(before), msg)
		}
	}
	if code, _, msg := runStatusCommand(t, "review", "tests", "-test", "T-001", "-decision", "edited", "-edit=-kind=tests"); code != 0 {
		t.Errorf("literal filename: exit %d, stderr %.120q", code, msg)
	}
}
