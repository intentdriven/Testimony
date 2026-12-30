package report

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
)

func TestRenderIncludesEveryEventFieldOnce(t *testing.T) {
	dir := setupSession(t)
	event := timeline.EventEntry(timeline.Interaction{Kind: "input", Selector: "#save", Text: "Save", Value: "yes", Route: "/form"}, 0)
	attached := event
	attached.T = 5
	utterance := timeline.SpeechEntry(timeline.Utterance{T0: 5, T1: 6, Speaker: "Alice", Text: "Save"})
	if err := session.WriteJSONL(filepath.Join(dir, session.TimelineFile), []timeline.MergedEntry{event, attached, utterance}); err != nil {
		t.Fatal(err)
	}
	got, err := Render(dir, 0)
	if err != nil {
		t.Fatal(err)
	}
	const fields = "input `#save` \"Save\" value=\"yes\" (/form)\n"
	want := "## Timeline\n\n- [00:00] " + fields + "\n**[00:05] Alice:** “Save”\n  - [00:05] " + fields + "\n## Findings"
	if !strings.Contains(got, want) {
		t.Fatalf("unexpected timeline:\n%s", got)
	}
}

func TestSpeechRenderingSinglePass(t *testing.T) {
	// A tab in a speaker name or an utterance needs a rendered copy.
	// Checking for an empty label must not make a second copy.
	s := "Save\tthe form"
	entry := timeline.Entry{Payload: map[string]any{"speaker": s, "text": s}}
	one := testing.AllocsPerRun(50, func() { _ = mdInline(s) })
	fields := testing.AllocsPerRun(50, func() {
		if speaker(entry) != "Save the form" || text(entry) != "Save the form" {
			t.Fatal("wrong speech text")
		}
	})
	if fields > 2*one {
		t.Fatalf("two fields allocated %.0f times versus %.0f for one rendering", fields, one)
	}
}

func benchmarkReport(b *testing.B, entries []timeline.MergedEntry) {
	b.Helper()
	dir := b.TempDir()
	if err := session.SaveManifest(dir, session.Manifest{Session: "fixture"}); err != nil {
		b.Fatal(err)
	}
	if err := session.WriteJSONL(filepath.Join(dir, session.TimelineFile), entries); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Render(dir, 0); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkReportPartition(b *testing.B) {
	entries := make([]timeline.MergedEntry, 8192)
	for i := range entries {
		if i%2 == 0 {
			entries[i] = timeline.SpeechEntry(timeline.Utterance{T0: float64(i), T1: float64(i + 1), Text: "Save"})
		} else {
			entries[i] = timeline.EventEntry(timeline.Interaction{Kind: "click", T: int64(i * 1000)}, 0)
		}
	}
	benchmarkReport(b, entries)
}

func BenchmarkReportEventFields(b *testing.B) {
	payload := strings.Repeat("save ", 800)
	entries := make([]timeline.MergedEntry, 256)
	for i := range entries {
		entries[i] = timeline.EventEntry(timeline.Interaction{Kind: "input", Selector: "#save", Text: "Save", Value: payload, Route: "/form", T: int64(i * 1000)}, 0)
	}
	benchmarkReport(b, entries)
}

func BenchmarkReportClock(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if session.Clock(float64(i%7200)-0.5) == "" {
			b.Fatal("empty clock")
		}
	}
}

func BenchmarkReportSpeechText(b *testing.B) {
	u := timeline.Entry{Payload: map[string]any{"text": strings.Repeat("Save the settings.\t", 200)}}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if len(text(u)) == 0 {
			b.Fatal("empty speech")
		}
	}
}

func TestReportSpeechAllocationOverhead(t *testing.T) {
	dir := setupSession(t)
	path := filepath.Join(dir, session.TimelineFile)
	const count = 2048
	entries := make([]timeline.MergedEntry, count)
	for i := range entries {
		entries[i] = timeline.SpeechEntry(timeline.Utterance{
			T0: float64(i), T1: float64(i + 1), Speaker: "P1", Text: "Save the settings.",
		})
	}
	if err := session.WriteJSONL(path, entries); err != nil {
		t.Fatal(err)
	}
	read := testing.AllocsPerRun(3, func() {
		if rows, err := timeline.ReadEntries(path); err != nil || len(rows) != count {
			t.Fatalf("read: %d entries, %v", len(rows), err)
		}
	})
	render := testing.AllocsPerRun(3, func() {
		got, err := Render(dir, DefaultWindow)
		if err != nil || strings.Count(got, "P1:** “Save the settings.”") != count {
			t.Fatalf("render did not include all utterances: %v", err)
		}
	})
	// The summary fields and formatted times should fit within one extra
	// allocation per simple line relative to the full timeline reader.
	if render-read > count {
		t.Errorf("%.0f allocations above full decoding for %d utterances", render-read, count)
	}
}
