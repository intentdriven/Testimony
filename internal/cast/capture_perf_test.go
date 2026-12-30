package cast

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
)

func TestImportChecksReadOnlyInteractionsBeforeScanning(t *testing.T) {
	dir := newSession(t, testT0)
	if err := os.WriteFile(filepath.Join(dir, session.InteractionsFile), []byte("prior\n"), 0o444); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, dir)
	var log bytes.Buffer
	if _, err := Run(Options{SessionDir: dir, Cast: fixture(t, fixtureV2), Log: &log}); err == nil || !strings.Contains(err.Error(), session.InteractionsFile) {
		t.Fatalf("expected a refusal naming the read-only interactions, got %v", err)
	}
	if log.Len() != 0 {
		t.Errorf("cast still processed for a read-only destination: %s", &log)
	}
	assertSessionUnchanged(t, dir, before)
}

func TestImportPreflightsSpeechAndEventIDs(t *testing.T) {
	for _, tc := range []struct {
		id        string
		collision bool
	}{
		{"ev-001", true}, {"ev-\u200b002", true}, {"ev-003", false}, {"ev-01", false},
	} {
		t.Run(tc.id, func(t *testing.T) {
			dir := newSession(t, testT0)
			// Preserve one click. Replace the old output, which does not
			// contribute to the number of new event IDs.
			prior := []timeline.Interaction{{T: testT0, Kind: "click"}, {T: testT0, Kind: OutputKind, Text: "old"}}
			if err := session.WriteJSONL(filepath.Join(dir, session.InteractionsFile), prior); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, session.TerminalCastFile), []byte("old archive"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := session.WriteJSONL(filepath.Join(dir, session.TranscriptFile), []timeline.Utterance{{ID: tc.id, T1: 1, Text: "Save"}}); err != nil {
				t.Fatal(err)
			}
			before := snapshot(t, dir)
			path := writeCast(t, `{"version":2}`, `[0,"o","new"]`)
			_, err := Run(Options{SessionDir: dir, Cast: path, Log: io.Discard})
			if tc.collision {
				if err == nil || !strings.Contains(err.Error(), "collides") {
					t.Errorf("want collision before import, got %v", err)
				}
				assertSessionUnchanged(t, dir, before)
			} else if err != nil {
				t.Fatal(err)
			} else if _, n, err := timeline.Merge(dir); err != nil || n != 2 {
				t.Fatalf("expected two events, got %d, %v", n, err)
			}
		})
	}
}

func TestReimportSizesKeptLineAfterShorterPriorRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), session.InteractionsFile)
	value := strings.Repeat("Save", 64)
	foreign := `{"kind":"input","t":1784300400000,"value":"` + value + `"}`
	prefix := `{"kind":"terminal_output"}` + "\n"
	if err := os.WriteFile(path, []byte(prefix+foreign+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	prior, err := readInteractionLines(path)
	if err != nil || len(prior.sized) != 1 || prior.sized[0].Value != value {
		t.Fatalf("lost the preserved entry while measuring its timeline size: %d records, %v", len(prior.sized), err)
	}
}

func TestBlankSplitImportKeepsPriorEvidence(t *testing.T) {
	dir := newSession(t, testT0)
	prior := writeCast(t, `{"version":2}`, `[0,"o","Saved"]`)
	mustRun(t, Options{SessionDir: dir, Cast: prior})
	before := snapshot(t, dir)
	blank := writeCast(t, `{"version":2}`, `[0,"o","`+strings.Repeat(" ", session.MaxJSONLLine)+`"]`)
	_, err := Run(Options{SessionDir: dir, Cast: blank, Log: io.Discard})
	if err == nil || !strings.Contains(err.Error(), "no importable output") {
		t.Errorf("expected a blank import refusal, got %v", err)
	}
	assertSessionUnchanged(t, dir, before)
}

func TestImportStopsWhenOutputAloneExceedsTimelineLimit(t *testing.T) {
	dir := newSession(t, testT0)
	// Eight individually valid 2 MiB records exceed the file budget even
	// before the existing interactions and transcript are counted. A bad
	// trailing event should never be reached.
	row := `[0,"o","` + strings.Repeat("x", session.MaxJSONLLine/2) + `\n"]`
	path := writeCast(t, `{"version":2}`, row, row, row, row, row, row, row, row, "bad")
	before := snapshot(t, dir)
	if _, err := Run(Options{SessionDir: dir, Cast: path, Log: io.Discard}); err == nil || !strings.Contains(err.Error(), session.TimelineFile) {
		t.Fatalf("expected early timeline refusal before the last event, got %v", err)
	}
	assertSessionUnchanged(t, dir, before)
}

func BenchmarkCastMixedReimport(b *testing.B) {
	dir := b.TempDir()
	path := filepath.Join(dir, session.InteractionsFile)
	line := strings.Repeat("x", 768)
	var current strings.Builder
	c := repeatedOutput(b, 2048, line)
	for range c.records {
		current.WriteString(`{"t":1784300400000,"kind":"click","text":"Save"}` + "\n")
		current.WriteString(`{"t":1784300400000,"kind":"terminal_output","text":"` + line + "\"}\n")
	}
	if err := os.WriteFile(path, []byte(current.String()), 0o600); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if n, err := c.rewriteInteractions(dir, dir, "record.cast"); err != nil || n != len(c.records) {
			b.Fatalf("replaced %d records: %v", n, err)
		}
	}
}

func BenchmarkCastOverBudget(b *testing.B) {
	dir := b.TempDir()
	if err := session.SaveManifest(dir, session.Manifest{Session: "s", T0EpochMS: testT0}); err != nil {
		b.Fatal(err)
	}
	body := "{\"version\":2}\n" + strings.Repeat(`[0,"o","`+strings.Repeat("x", 256<<10)+`\n"]`+"\n", 120)
	if err := os.WriteFile(filepath.Join(dir, session.TerminalCastFile), []byte(body), 0o600); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Run(Options{SessionDir: dir, Log: io.Discard}); err == nil {
			b.Fatal("expected size refusal")
		}
	}
}

func TestCastBudgetRefreshesWithFrameTime(t *testing.T) {
	c := coalescer{t0: testT0}
	for _, ms := range []int64{0, 0, 1234567, 1234567} {
		if err := c.add(castEvent{US: ms * 1000, Data: "alpha\nbeta\n"}); err != nil {
			t.Fatal(err)
		}
		rec := c.records[len(c.records)-1]
		size, err := session.EncodedLen(timeline.EventEntry(rec, testT0))
		if err != nil {
			t.Fatal(err)
		}
		// beta plus the two encoded bytes of a newline.
		if c.budget != session.MaxJSONLLine-castEntryIDMargin-(size-6) {
			t.Errorf("stale line budget at %d ms", ms)
		}
	}
}

func TestScanReusesEventFields(t *testing.T) {
	const events = 512
	const row = `[0.001,"o","echo"]`
	raw := []byte(row)
	var seconds float64
	var code, data string
	fields := []any{&seconds, &code, &data}
	decode := testing.AllocsPerRun(5, func() {
		if err := json.Unmarshal(raw, &fields); err != nil {
			t.Fatal(err)
		}
	})
	src := "{\"version\":3}\n" + strings.Repeat(row+"\n", events)
	scan := testing.AllocsPerRun(5, func() {
		var last castEvent
		_, err := scanCast(strings.NewReader(src), "session.cast", nil, func(e castEvent) error {
			last = e
			return nil
		})
		if err != nil || last.US != events*1000 || last.Data != data {
			t.Fatalf("last event %+v, error %v", last, err)
		}
	})
	// The scanner and header fit within one extra allocation per event.
	if scan > events*(decode+1) {
		t.Errorf("%.0f allocations for %d events against %.0f for decoding alone", scan, events, events*decode)
	}
}

func BenchmarkCastParseOutput(b *testing.B) {
	raw := []byte(`[1.234,"o","build: compiling module\r\n"]`)
	b.ReportAllocs()
	var us int64
	var parser eventParser
	for i := 0; i < b.N; i++ {
		e, err := parser.parse(raw, "session.cast", 2, 2, &us)
		if err != nil || e.Data != "build: compiling module\r\n" {
			b.Fatalf("%q, %v", e.Data, err)
		}
	}
}

func TestCastBudgetRefreshReusesEncoder(t *testing.T) {
	var us int64
	single := testing.AllocsPerRun(512, func() {
		us += 1000
		probe := timeline.Interaction{T: testT0 + us/1000, Kind: OutputKind, Text: "x"}
		if _, err := session.EncodedLen(timeline.EventEntry(probe, testT0)); err != nil {
			t.Fatal(err)
		}
	})
	c := coalescer{t0: testT0}
	refresh := testing.AllocsPerRun(512, func() {
		us += 1000
		if err := c.begin(us); err != nil {
			t.Fatal(err)
		}
		c.open = false
	})
	if refresh >= single {
		t.Errorf("refresh allocated %.0f times against %.0f for a new encoder", refresh, single)
	}
}

func BenchmarkCastLineBudgets(b *testing.B) {
	var c coalescer
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		// Lines in a burst have distinct capture times but can share
		// the same recorded millisecond and envelope.
		for j := 0; j < 100; j++ {
			if err := c.begin(int64(i*1000 + j)); err != nil {
				b.Fatal(err)
			}
			c.open = false
		}
	}
}

func BenchmarkCastLongLine(b *testing.B) {
	e := castEvent{Data: strings.Repeat("hello λ ", 32<<10)}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var c coalescer
		if err := c.add(e); err != nil {
			b.Fatal(err)
		}
		if c.text.String() != e.Data {
			b.Fatal("pending line differs")
		}
	}
}

func BenchmarkCastPriorOutput(b *testing.B) {
	path := filepath.Join(b.TempDir(), session.InteractionsFile)
	row := []byte(`{"kind":"terminal_output","text":"` + strings.Repeat("x", 4000) + "\"}\n")
	if err := os.WriteFile(path, bytes.Repeat(row, 256), 0600); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		prior, err := readInteractionLines(path)
		if err != nil || prior.replaced != 256 {
			b.Fatalf("replaced %d: %v", prior.replaced, err)
		}
	}
}

func TestFirstImportReservesInteractionBuffer(t *testing.T) {
	for _, text := range []string{"completed\r\n", "\x1b[32mOK\x1b[0m \x1b[1mcompleted\x1b[0m\r\n"} {
		c := run(t, 0, out(0, strings.Repeat(text, 256)))
		line, err := json.Marshal(c.records[0])
		if err != nil {
			t.Fatal(err)
		}
		line = append(line, '\n')
		// Start each trial with just the original backing array. A reused
		// bytes.Buffer would retain any growth from the warm-up pass.
		reserved := c.interactionBuffer(nil).Bytes()
		allocs := testing.AllocsPerRun(5, func() {
			buf := bytes.NewBuffer(reserved)
			for range c.records {
				buf.Write(line)
			}
		})
		if allocs != 0 {
			t.Errorf("first import buffer grew %.0f times for %d rows of %q", allocs, len(c.records), text)
		}
	}
}

func TestRewriteDoesNotDecodeItsOwnRecords(t *testing.T) {
	dir, dest := t.TempDir(), t.TempDir()
	const count = 256
	c := repeatedOutput(t, count, "row\r\n")
	// The typed records are already in memory. A second JSON decode
	// allocates a struct, time pointer, strings, and decoder state per row.
	allocs := testing.AllocsPerRun(3, func() {
		if _, err := c.rewriteInteractions(dir, dest, "sample.cast"); err != nil {
			t.Fatal(err)
		}
	})
	if allocs > count*6 {
		t.Fatalf("rewriting %d terminal events made %.0f allocations", count, allocs)
	}
}

func TestReimportDecodesKeptInteractionsOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), session.InteractionsFile)
	const count = 256
	line := []byte(`{"t":1784300400000,"kind":"click","text":"Save"}`)
	if err := os.WriteFile(path, bytes.Repeat(append(line, '\n'), count), 0600); err != nil {
		t.Fatal(err)
	}
	allocs := testing.AllocsPerRun(3, func() {
		prior, err := readInteractionLines(path)
		if err != nil || len(prior.sized) != count {
			t.Fatalf("kept %d rows: %v", len(prior.sized), err)
		}
	})
	oneDecode := testing.AllocsPerRun(3, func() {
		for range count {
			var rec timeline.Interaction
			if err := json.Unmarshal(line, &rec); err != nil {
				t.Fatal(err)
			}
		}
	})
	if allocs > oneDecode+count {
		t.Fatalf("kept records: %.0f allocations for %.0f needed by one decode", allocs, oneDecode)
	}
}

func TestReimportRecognizesEscapedAndMalformedPriorOutput(t *testing.T) {
	path := filepath.Join(t.TempDir(), session.InteractionsFile)
	const keep = `{"kind":"click","text":"terminal_output"}` + "\n" + `{"kind":"note","text":0}` + "\n"
	const earlier = `{"kind":"terminal\u005foutput","text":"first"}
{"kind":"terminal\u005foutput","text":0}
{"kind":"terminal_output","text":0}
`
	if err := os.WriteFile(path, []byte(earlier+keep), 0600); err != nil {
		t.Fatal(err)
	}
	prior, err := readInteractionLines(path)
	if err != nil || string(prior.kept) != keep || prior.replaced != 3 || len(prior.sized) != 1 {
		t.Fatalf("incorrect replacement: %d replaced, %q kept: %v", prior.replaced, prior.kept, err)
	}
}

func repeatedOutput(b testing.TB, n int, text string) *coalescer {
	b.Helper()
	c := &coalescer{t0: testT0}
	for i := 0; i < n; i++ {
		if err := c.add(out(0, text)); err != nil {
			b.Fatal(err)
		}
		if err := c.flush(); err != nil {
			b.Fatal(err)
		}
	}
	return c
}

func BenchmarkCastRewrite(b *testing.B) {
	dir, dest := b.TempDir(), b.TempDir()
	c := repeatedOutput(b, 256, strings.Repeat("x", 512))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := c.rewriteInteractions(dir, dest, "record.cast"); err != nil {
			b.Fatal(err)
		}
	}
}
