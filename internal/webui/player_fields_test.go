package webui_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/webui"
)

func TestBrowserDeliversOnlyDisplayFields(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	path := create(t, h, `{"app":"Settings"}`, map[string]string{"transcript": `{"id":"utt-001","t0":0,"t1":2,"text":"Save"}`})
	file := filepath.Join(root, filepath.Base(path), session.TimelineFile)
	const rows = `{"t":0,"id":"utt-001","src":"speech","payload":{"speaker":"P1","text":"Save","t1":2,"words":[],"extra":"unused","route":"unused"}}
{"t":1,"id":"ev-001","src":"event","payload":{"kind":"input","selector":"#name","route":"/settings","value":"Alice","text":"Name","debug":{"trace":"unused"},"window":"unused","speaker":"unused"}}
{"t":2,"id":"ev-002","src":"event","payload":{"text":["unused"],"selector":{"nested":"unused"},"kind":123,"value":false}}
`
	if err := os.WriteFile(file, []byte(rows), 0o600); err != nil {
		t.Fatal(err)
	}
	w := request(h, "GET", path, "")
	if w.Code != 200 || strings.Contains(w.Body.String(), "unused") {
		t.Error("session view sent unconsumed evidence fields")
	}
	data := fetch[workspace](t, h, "GET", path, "")
	if len(data.Timeline) != 3 {
		t.Fatal("missing timeline")
	}
	speech, event, empty := data.Timeline[0].Payload, data.Timeline[1].Payload, data.Timeline[2].Payload
	if len(speech) != 4 || speech["window"] == nil || len(event) != 5 || event["value"] != "Alice" || len(empty) != 0 || empty == nil {
		t.Error("unexpected player fields")
	}
	if after, err := os.ReadFile(file); err != nil || string(after) != rows {
		t.Fatal("opening a session modified saved evidence")
	}
}

func TestPlayerChecksTimesBeforeDiscardingFields(t *testing.T) {
	root := t.TempDir()
	h := unlocked(t, webui.Options{Root: root}, host)
	path := create(t, h, `{"app":"Settings"}`, map[string]string{"transcript": `{"t0":0}`})
	file := filepath.Join(root, filepath.Base(path), session.TimelineFile)
	// Events do not display a t1, but the reader still validates it.
	const invalid = `{"t":1,"id":"ev-001","src":"event","payload":{"kind":"click","t1":1000000001}}`
	if err := os.WriteFile(file, []byte(invalid), 0600); err != nil {
		t.Fatal(err)
	}
	if w := request(h, "GET", path, ""); w.Code != 422 {
		t.Errorf("invalid time in an unused field returned %d", w.Code)
	}
}
