package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/Testimony/internal/analyze"
	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
)

func BenchmarkWriteDocumentFile(b *testing.B) {
	f, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		b.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = f
	b.Cleanup(func() { os.Stdout = old; f.Close() })
	path := filepath.Join(b.TempDir(), "report.md")
	doc := strings.Repeat("Alice checks her settings.\n", 32768)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if code := writeDocument(path, doc); code != 0 {
			b.Fatalf("write exited with %d", code)
		}
	}
}

func statusTimeline(t testing.TB, count int, reverse bool) string {
	t.Helper()
	dir := t.TempDir()
	if err := session.SaveManifest(dir, session.Manifest{Session: "fixture"}); err != nil {
		t.Fatal(err)
	}
	var rows strings.Builder
	for i := 1; i <= count; i++ {
		second := i
		if reverse {
			second = count - i
		}
		fmt.Fprintf(&rows, `{"t":%d,"src":"event","id":"ev-%03d","payload":{"kind":"click","text":"Settings"}}`+"\n", second, i)
	}
	if err := os.WriteFile(filepath.Join(dir, session.TimelineFile), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func BenchmarkStatusWithTimeline(b *testing.B) {
	out, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		b.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = out
	b.Cleanup(func() { os.Stdout = old; out.Close() })
	for _, order := range []string{"ordered", "reversed"} {
		b.Run(order, func(b *testing.B) {
			dir := statusTimeline(b, 30000, order == "reversed")
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if code := Run([]string{"status", "-session", dir}); code != 0 {
					b.Fatalf("status exited with %d", code)
				}
			}
		})
	}
}

func TestStatusAllocatesLessThanLoadingAllEvents(t *testing.T) {
	const count = 4096
	dir := statusTimeline(t, count, true)
	loaded := testing.AllocsPerRun(3, func() {
		if entries, err := analyze.LoadTimeline(dir); err != nil || len(entries) != count {
			t.Fatalf("load: %d entries, %v", len(entries), err)
		}
	})
	summary := testing.AllocsPerRun(3, func() {
		code, out, msg := runStatusCommand(t, "status", "-session", dir)
		if code != 0 || !strings.Contains(out, "Timeline ready") {
			t.Fatalf("status: %d, %q, %q", code, out, msg)
		}
	})
	// Compare with this toolchain's decoder instead of a wall-clock limit.
	if summary >= loaded {
		t.Errorf("summary allocated %.0f objects, full timeline %.0f", summary, loaded)
	}
}

func newerEvents(t testing.TB, n int) (string, session.Manifest) {
	t.Helper()
	dir := t.TempDir()
	man := session.Manifest{Session: "same recording", T0EpochMS: 1000}
	if err := session.SaveManifest(dir, man); err != nil {
		t.Fatal(err)
	}
	events := make([]timeline.Interaction, n)
	for i := range events {
		events[i] = timeline.Interaction{T: int64(i) + 1000, Kind: "click", Text: "Settings"}
	}
	if err := session.WriteJSONL(filepath.Join(dir, session.InteractionsFile), events); err != nil {
		t.Fatal(err)
	}
	if _, _, err := timeline.Merge(dir); err != nil {
		t.Fatal(err)
	}
	stamp := time.Unix(1_700_000_000, 0)
	if err := os.Chtimes(filepath.Join(dir, session.TimelineFile), stamp, stamp); err != nil {
		t.Fatal(err)
	}
	return dir, man
}

func TestComparisonReusesDecodedTimeline(t *testing.T) {
	const count = 4096
	dir, man := newerEvents(t, count)
	separate := testing.AllocsPerRun(3, func() {
		if entries, err := analyze.LoadTimeline(dir); err != nil || len(entries) != count {
			t.Fatalf("timeline: %d rows, %v", len(entries), err)
		}
		if _, n, err := timeline.CheckInputs(dir, man); err != nil || n != count {
			t.Fatalf("inputs: %d events, %v", n, err)
		}
	})
	combined := testing.AllocsPerRun(3, func() {
		if _, cmd, err := evidenceStep(dir, man); err != nil || cmd != "report" {
			t.Fatalf("step: %s, %v", cmd, err)
		}
	})
	if combined >= separate {
		t.Errorf("combined check allocated %.0f times versus %.0f for full reads", combined, separate)
	}
}

func BenchmarkStatusIdenticalReimport(b *testing.B) {
	dir, man := newerEvents(b, 30000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, action, err := evidenceStep(dir, man); err != nil || action != "report" {
			b.Fatalf("status %s, %v", action, err)
		}
	}
}
