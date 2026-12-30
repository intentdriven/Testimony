package drafttests

import (
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/analyze"
	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
)

type countedValue int

func (v *countedValue) MarshalJSON() ([]byte, error) {
	*v++
	return []byte(`"shared"`), nil
}

func TestWindowWriterReusesSharedEntries(t *testing.T) {
	var count countedValue
	entries := []timeline.Entry{
		{T: 1, Src: "event", Payload: map[string]any{"text": "first"}},
		{T: 2, Src: "event", Payload: map[string]any{"text": &count}},
		{T: 3, Src: "event", Payload: map[string]any{"text": "last"}},
	}
	var out session.ModelDocument
	write := WindowWriter(&out, [][]timeline.Entry{entries[1:], nil, entries[:2]})
	for i := 0; i < 3; i++ {
		if err := write(i); err != nil {
			t.Fatal(err)
		}
		out.WriteString(strings.Repeat(" ", 4096)) // Force growth between writes.
	}
	got := out.String()
	if count != 1 || strings.Count(got, `"shared"`) != 2 || strings.Count(got, `"first"`) != 1 || strings.Count(got, `"last"`) != 1 {
		t.Fatalf("shared entry encoded %d times, output %q", count, strings.ReplaceAll(got, " ", ""))
	}
}

func TestWindowWriterAvoidsRepeatedGrowth(t *testing.T) {
	entries := make([]timeline.Entry, 128)
	for i := range entries {
		entries[i] = timeline.Entry{T: float64(i), Src: "event", Payload: map[string]any{"kind": "click", "selector": "#save"}}
	}
	windows := make([][]timeline.Entry, 64)
	for i := range windows {
		windows[i] = entries
	}
	var out session.ModelDocument
	write := WindowWriter(&out, windows)
	growth := 0
	for i := range windows {
		capacity := out.Cap()
		if err := write(i); err != nil {
			t.Fatal(err)
		}
		if out.Cap() != capacity {
			growth++
		}
	}
	if growth > 2 || strings.Count(out.String(), "#save") != len(entries)*len(windows) {
		t.Errorf("%d buffer growths writing %d overlapping windows", growth, len(windows))
	}
}

func TestWindowsIncludesDecimalEndpoints(t *testing.T) {
	entries := []timeline.Entry{
		{T: 0.2999999, Src: "event", ID: "outside"},
		{T: 0.3, Src: "event", ID: "boundary"},
		{T: 10.3, Src: "speech", ID: "speech"},
	}
	got := Windows(entries, []analyze.Finding{{Evidence: []string{"speech"}}}, 10)
	if len(got[0]) != 2 || got[0][0].ID != "boundary" {
		t.Fatalf("want boundary and speech in the default window, got %v", got)
	}
}
