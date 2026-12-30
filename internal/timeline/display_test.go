package timeline

import (
	"strings"
	"testing"
)

func TestTerminalDisplayMetadata(t *testing.T) {
	const open = "\x1b]8;id=1;docs/start\x1b\\"
	const closeLink = "\x1b]8;;\x1b\\"
	for _, tc := range []struct{ input, want string }{
		{"\x1b]0;Window title\aSave", "Save"},
		{"\u009d2;Title\u009cOpen", "Open"},
		{open + "\x1b[32mRésumé\x1b[0m" + closeLink, "Résumé"},
		{"\u009d8;;ref\aGo\x1b]8;;\u009c", "Go"},
		{"literal ]8;;ref and [31m", "literal ]8;;ref and [31m"},
		{"partial " + open[:len(open)-1], "partial " + open[:len(open)-1]},
		{"\x1b]0;unfinished\nVisible\a", "\x1b]0;unfinished\nVisible\a"},
		{"\x1b]0;unfinished\x1b[34mVisible\a", "\x1b]0;unfinishedVisible\a"},
		{"\u009dpartial" + open + "Click" + closeLink, "\u009dpartialClick"},
		{strings.Repeat("\u009d", 4096) + "text", strings.Repeat("\u009d", 4096) + "text"},
	} {
		entry := Entry{Src: "event", Payload: map[string]any{"kind": TerminalOutputKind, "text": tc.input}}
		if got := entry.ForDisplay().Payload["text"]; got != tc.want {
			t.Errorf("display %.80q = %.80q, want %.80q", tc.input, got, tc.want)
		}
		if entry.Payload["text"] != tc.input {
			t.Fatal("display changed the source evidence")
		}
		entry.Payload["kind"] = "click"
		if entry.ForDisplay() != &entry {
			t.Fatal("non-terminal event was rewritten")
		}
	}
}
