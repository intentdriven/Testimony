package webui_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/webui"
)

func TestBrowserTimelineDisplaysTerminalText(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	const rows = `{"t":2000,"kind":"terminal_output","text":"\u009d0;Title\u009c\u001b[34m\u001b]8;;target\u0007docs\u001b]8;;\u0007\u001b[0m [0m\r\n"}
{"t":3000,"kind":"click","text":"\u001b[34mSave"}
{"t":4000,"kind":"terminal_output","text":"\u001b[33mP\u202eath\u200b\u001b[0m\nDone"}`
	path := create(t, h, `{"t0_epoch_ms":2000}`, map[string]string{"interactions": rows})
	file := filepath.Join(root, filepath.Base(path), session.TimelineFile)
	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	data := fetch[workspace](t, h, "GET", path, "")
	if len(data.Timeline) != 3 || data.Timeline[0].ID != "ev-001" ||
		data.Timeline[2].Payload["text"] != "Path\nDone" ||
		data.Timeline[0].Payload["text"] != "docs [0m\n" || data.Timeline[1].Payload["text"] != "\x1b[34mSave" {
		t.Errorf("unexpected browser timeline: %#v", data.Timeline)
	}
	if after, err := os.ReadFile(file); err != nil || string(after) != string(before) {
		t.Errorf("opening the browser view changed the saved timeline: %v", err)
	}
}
