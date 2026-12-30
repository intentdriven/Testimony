package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/session"
)

func TestTerminalDisplayInRequestsAndIssueDrafts(t *testing.T) {
	dir, repo := mappableSession(t)
	path := filepath.Join(dir, session.TimelineFile)
	rows, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// A private parameter, stacked colors, a C1 reset and a cursor control
	// surround a link label and literal brackets. The final CSI is incomplete.
	const extra = `{"t":2,"src":"event","id":"ev-002","payload":{"kind":"terminal_output","text":"\u001b]0;HiddenTitle\u0007\u001b[?25l\u001b[1m\u001b[38;5;25m\u001b]8;;HiddenTarget\u001b\\✓\u001b]8;;\u001b\\ [31m\u009b0m\u001b[1 q\r\n"}}
{"t":2,"src":"event","id":"ev-003","payload":{"kind":"terminal_output","text":"partial\u001b[12"}}
{"t":2,"src":"event","id":"ev-004","payload":{"kind":"click","text":"\u001b[35mSave"}}
`
	rows = append(rows, extra...)
	if err := os.WriteFile(path, rows, 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"analyze", "-session", dir},
		{"draft-tests", "-session", dir},
		{"map", "-session", dir, "-repo", repo},
	} {
		code, out, msg := runStatusCommand(t, args...)
		if code != 0 {
			t.Fatalf("%s: %s", args[0], msg)
		}
		for _, want := range []string{
			`"id":"ev-002","payload":{"kind":"terminal_output","text":"✓ [31m\r\n"}`,
			`"text":"partial\u001b[12"`,
			`"text":"\u001b[35mSave"`,
		} {
			if !strings.Contains(out, want) {
				t.Errorf("%s request lacks %s", args[0], want)
			}
		}
	}
	const ref = `{"id":"R-001","finding":"F-001","session":"s","path":"src/Save.tsx","line":2,"role":"owner","status":"proposed"}`
	if err := os.WriteFile(filepath.Join(dir, session.RefsFile), []byte(ref), 0600); err != nil {
		t.Fatal(err)
	}
	code, out, msg := runStatusCommand(t, "map", "-session", dir, "-render")
	if code != 0 || !strings.Contains(out, `“✓ \[31m”`) || !strings.Contains(out, `“\[35mSave”`) {
		t.Errorf("map -render: %s%s", msg, out)
	}
	if after, err := os.ReadFile(path); err != nil || string(after) != string(rows) {
		t.Errorf("rendering changed the saved timeline: %v", err)
	}
}
