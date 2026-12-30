package timeline

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/session"
)

func TestSortByTimeKeepsTiesAndReusesOrderedInput(t *testing.T) {
	rows := []Entry{{T: 1, ID: "first"}, {T: 0, ID: "earlier"}, {T: 1, ID: "second"}}
	SortByTime(rows)
	if rows[0].ID != "earlier" || rows[1].ID != "first" || rows[2].ID != "second" {
		t.Fatalf("unstable order: %v", rows)
	}
	if allocs := testing.AllocsPerRun(10, func() { SortByTime(rows) }); allocs != 0 {
		t.Errorf("already chronological entries allocated %.0f times", allocs)
	}
}

func BenchmarkSortMergedTimeline(b *testing.B) {
	entries := make([]Entry, 60000)
	for i := range entries {
		entries[i].T = float64(i / 3)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		SortByTime(entries)
	}
}

func TestBuildEntriesFixedPayloadCost(t *testing.T) {
	const count = 128
	events := make([]Interaction, count)
	speech := make([]Utterance, count)
	allocations := func() float64 {
		return testing.AllocsPerRun(5, func() { BuildEntries(1000, speech, events) })
	}
	for i := range events {
		events[i] = Interaction{T: 1000, Kind: "input"}
		speech[i] = Utterance{T0: 0, T1: 1}
	}
	empty := allocations()
	for i := range events {
		events[i] = Interaction{T: 1000, Kind: "input", Selector: "#name", Route: "#general", Text: "Name", Value: "Alice"}
		speech[i] = Utterance{T0: 0, T1: 1, Speaker: "Alice", Text: "Save", Words: []Word{{W: "Save", T: 0}}}
	}
	// Fields refer to existing strings or word slices. Their number should
	// not add a separate allocation per field per timeline record.
	if full := allocations(); full > empty+count {
		t.Errorf("adding payload fields increased allocations from %.0f to %.0f for %d pairs", empty, full, count)
	}
}

func TestMergedEntryWireFormat(t *testing.T) {
	events := []Interaction{
		{T: 1200, Kind: "input", Selector: "#name", Route: "#general", Text: "<Name & value>", Value: "Alice"},
		{T: 900, Kind: "click"},
	}
	utterances := []Utterance{
		{ID: "u1", T0: 0, T1: 0},
		{ID: "u2", T0: 0.2, T1: 1, Speaker: "Alice", Text: "Save", Words: []Word{{W: "Save", T: 0.2}}},
	}
	path := filepath.Join(t.TempDir(), session.TimelineFile)
	if err := session.WriteJSONL(path, BuildEntries(1000, utterances, events)); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"t":-0.1,"src":"event","id":"ev-002","payload":{"kind":"click"}}
{"t":0,"src":"speech","id":"u1","payload":{"speaker":"","t1":0,"text":""}}
{"t":0.2,"src":"speech","id":"u2","payload":{"speaker":"Alice","t1":1,"text":"Save","words":[{"w":"Save","t":0.2}]}}
{"t":0.2,"src":"event","id":"ev-001","payload":{"kind":"input","route":"#general","selector":"#name","text":"<Name & value>","value":"Alice"}}
`
	if string(got) != want {
		t.Fatalf("unexpected timeline bytes:\n%s", got)
	}
}

func TestIndividualEntryMatchesBatch(t *testing.T) {
	ev := Interaction{T: 1080, Kind: "click", Selector: "#save", Text: "Save", Value: "yes", Route: "/form"}
	u := Utterance{ID: "utt-001", T0: .08, T1: 2, Speaker: "Alice", Text: "Save", Words: []Word{{W: "Save", T: .08}}}
	got := []MergedEntry{SpeechEntry(u), EventEntry(ev, 1000)}
	want := BuildEntries(1000, []Utterance{u}, []Interaction{ev})
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("single-entry preflight differs from merge: got %#v, want %#v", got, want)
	}
}

func TestEventIDGrowthAtDigitBoundaries(t *testing.T) {
	for _, n := range []int64{1, 999, 1000, 9999, 10000, math.MaxInt64} {
		want := int64(len(fmt.Sprintf("ev-%03d", n)) - len("ev-001"))
		if got := EventIDGrowth(n); got != want {
			t.Errorf("event %d: growth %d, want %d", n, got, want)
		}
	}
	if allocs := testing.AllocsPerRun(50, func() { _ = EventIDGrowth(12457) }); allocs != 0 {
		t.Errorf("ID width checks allocate %.0f objects per event", allocs)
	}
}

func TestBuildEntriesInterleavesStableTies(t *testing.T) {
	utts := []Utterance{{ID: "a", T0: 1}, {ID: "b", T0: 1}, {ID: "c", T0: 3}}
	events := []Interaction{{T: 1000}, {T: 2000}, {T: 2000}, {T: 3000}}
	check := func(want ...string) {
		t.Helper()
		var got []string
		for _, e := range BuildEntries(1000, utts, events) {
			got = append(got, e.ID)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("order %v, want %v", got, want)
		}
	}
	check("ev-001", "a", "b", "ev-002", "ev-003", "ev-004", "c")
	utts[0], utts[2] = utts[2], utts[0]
	check("ev-001", "b", "a", "ev-002", "ev-003", "ev-004", "c")
	events[0], events[3] = events[3], events[0]
	check("ev-004", "b", "a", "ev-002", "ev-003", "ev-001", "c")
	utts[0], utts[2] = utts[2], utts[0]
	check("ev-004", "a", "b", "ev-002", "ev-003", "ev-001", "c")
}

func TestMergeChecksOnlyActualEventIDs(t *testing.T) {
	dir := t.TempDir()
	if err := session.SaveManifest(dir, session.Manifest{Session: "fixture", T0EpochMS: 1000}); err != nil {
		t.Fatal(err)
	}
	if err := session.WriteJSONL(filepath.Join(dir, session.InteractionsFile), []Interaction{{T: 1080, Kind: "click"}}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, session.TranscriptFile)
	us := []Utterance{{ID: "ev-0001"}, {ID: "ev-002"}, {ID: "ev-01"}}
	if err := session.WriteJSONL(path, us); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Merge(dir); err != nil {
		t.Fatalf("distinct transcript IDs: %v", err)
	}
	us[0].ID = "ev-00\u200b1"
	if err := session.WriteJSONL(path, us); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Merge(dir); err == nil || !strings.Contains(err.Error(), "collides") {
		t.Fatalf("actual collision after normalizing IDs: %v", err)
	}
}

func TestCheckSizeStopsAtFirstExceededLimit(t *testing.T) {
	// Eight half-line records already cross the file budget including
	// envelopes. Don't encode a later, individually oversized record.
	half := strings.Repeat("x", session.MaxJSONLLine/2)
	var utterances []Utterance
	var events []Interaction
	for i := 0; i < session.MaxJSONLBytes/len(half); i++ {
		utterances = append(utterances, Utterance{Text: half})
		events = append(events, Interaction{Kind: "paste", Text: half})
	}
	last := []Interaction{{Kind: "paste", Text: half + half}}
	for _, err := range []error{checkSize(0, utterances, last), checkSize(0, nil, events, last)} {
		if err == nil || !strings.Contains(err.Error(), "merged "+session.TimelineFile) {
			t.Errorf("want file budget error before last line, got %v", err)
		}
	}
}

var sizedEvent, sizedSpeech MergedEntry

func BenchmarkSingleEntries(b *testing.B) {
	ev := Interaction{T: 1400, Kind: "click", Selector: "#save"}
	u := Utterance{ID: "utt-001", T0: 1, T1: 2, Speaker: "Alice", Text: "Save"}
	for i := 0; i < b.N; i++ {
		sizedEvent = EventEntry(ev, 1000)
		sizedSpeech = SpeechEntry(u)
	}
}

func BenchmarkEventIDGrowth(b *testing.B) {
	for i := 0; i < b.N; i++ {
		if EventIDGrowth(int64(10000+i)) < 2 {
			b.Fatal("missing growth")
		}
	}
}

func BenchmarkBuildEntriesOrdered(b *testing.B) {
	us := make([]Utterance, 4096)
	evs := make([]Interaction, len(us))
	for i := range us {
		us[i] = Utterance{T0: float64(i), T1: float64(i + 1), Text: "Next"}
		evs[i] = Interaction{T: int64(i*1000 + 500), Kind: "click"}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		BuildEntries(0, us, evs)
	}
}

func BenchmarkMergeEventIDs(b *testing.B) {
	dir := b.TempDir()
	if err := session.SaveManifest(dir, session.Manifest{Session: "fixture", T0EpochMS: 1000}); err != nil {
		b.Fatal(err)
	}
	events := make([]Interaction, 8192)
	for i := range events {
		events[i] = Interaction{T: int64(1000 + i), Kind: "click"}
	}
	if err := session.WriteJSONL(filepath.Join(dir, session.InteractionsFile), events); err != nil {
		b.Fatal(err)
	}
	if err := session.WriteJSONL(filepath.Join(dir, session.TranscriptFile), []Utterance{{ID: "utt-001", Text: "Save"}}); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, _, err := Merge(dir); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCheckSizeOverBudget(b *testing.B) {
	block := strings.Repeat("x", session.MaxJSONLLine/4)
	events := make([]Interaction, 48)
	for i := range events {
		events[i] = Interaction{Kind: "paste", Text: block}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := checkSize(0, nil, events); err == nil {
			b.Fatal("accepted over-budget input")
		}
	}
}

func TestCheckedUtteranceWordStorage(t *testing.T) {
	ts := 1.0
	raw := rawUtterance{T0: &ts}
	for len(raw.Words) < 29 {
		raw.Words = append(raw.Words, rawWord{W: "Save", T: &ts})
	}
	u, err := checkUtterance("transcript", raw, 1, make(map[string]int))
	if err != nil {
		t.Fatal(err)
	}
	if got := u.Words; len(got) != 29 || cap(got) > 29 {
		t.Fatalf("word storage length=%d capacity=%d; segment contains 29 words", len(got), cap(got))
	}
}

func TestCheckSizeSharesEncoder(t *testing.T) {
	const count = 2048
	events := make([]Interaction, count)
	for i := range events {
		events[i] = Interaction{Kind: "click", Text: "<Save>", T: int64(1000 + i)}
	}
	oneAtATime := testing.AllocsPerRun(3, func() {
		for _, e := range events {
			if _, err := session.EncodedLen(EventEntry(e, 1000)); err != nil {
				t.Fatal(err)
			}
		}
	})
	together := testing.AllocsPerRun(3, func() {
		if err := checkSize(1000, nil, events[:1000], events[1000:]); err != nil {
			t.Fatal(err)
		}
	})
	if oneAtATime-together < count {
		t.Errorf("measuring %d events together allocates %.0f times, individually %.0f", count, together, oneAtATime)
	}
}

func BenchmarkCheckMergeSize(b *testing.B) {
	rows := make([]Interaction, 30000)
	for i := range rows {
		rows[i] = Interaction{T: int64(i + 1000), Kind: "click", Text: "Settings"}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := checkSize(1000, nil, rows); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkReadTimelineRows(b *testing.B) {
	path := filepath.Join(b.TempDir(), session.TimelineFile)
	const count = 30000
	rows := make([]Interaction, count)
	for i := range rows {
		rows[i] = Interaction{T: int64(1000 + i), Kind: "click", Text: "Save"}
	}
	if err := session.WriteJSONL(path, BuildEntries(1000, nil, rows)); err != nil {
		b.Fatal(err)
	}
	b.Run("decoded", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if got, err := session.ReadPlainJSONL[rawEntry](path); err != nil || len(got) != count {
				b.Fatalf("decoded %d rows: %v", len(got), err)
			}
		}
	})
	b.Run("validated", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if got, err := ReadEntries(path); err != nil || len(got) != count {
				b.Fatalf("validated %d rows: %v", len(got), err)
			}
		}
	})
}

func alignedSpeech(b testing.TB, count int) string {
	b.Helper()
	dir := b.TempDir()
	rows := make([]Utterance, count)
	for i := range rows {
		start := float64(i * 8)
		u := Utterance{ID: fmt.Sprintf("utt-%03d", i+1), T0: start, T1: start + 7, Text: "Open the menu and save the settings"}
		for j, word := range strings.Fields(u.Text) {
			u.Words = append(u.Words, Word{W: word, T: start + float64(j)})
		}
		rows[i] = u
	}
	if err := session.WriteJSONL(filepath.Join(dir, session.TranscriptFile), rows); err != nil {
		b.Fatal(err)
	}
	return dir
}

func TestReadInputsReusesWordBuffer(t *testing.T) {
	const count = 1024
	dir := alignedSpeech(t, count)
	path := filepath.Join(dir, session.TranscriptFile)
	decoded := testing.AllocsPerRun(3, func() {
		if raw, err := session.ReadPlainJSONL[rawUtterance](path); err != nil || len(raw) != count {
			t.Fatalf("raw: %d rows, %v", len(raw), err)
		}
	})
	checked := testing.AllocsPerRun(3, func() {
		speech, _, err := readInputs(dir, session.Manifest{})
		if err != nil || len(speech) != count {
			t.Fatalf("read: %d rows, %v", len(speech), err)
		}
		for i, u := range speech {
			if len(u.Words) != 7 || u.Words[6].T != float64(i*8+6) {
				t.Fatalf("word storage changed at %d: %v", i, u.Words)
			}
		}
	})
	if checked >= decoded {
		t.Fatalf("checking %d aligned rows allocated %.0f times against %.0f for full raw decoding", count, checked, decoded)
	}
}

func BenchmarkReadAlignedSpeech(b *testing.B) {
	dir := alignedSpeech(b, 8000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if rows, _, err := readInputs(dir, session.Manifest{}); err != nil || len(rows) != 8000 {
			b.Fatalf("read: %d rows, %v", len(rows), err)
		}
	}
}

func BenchmarkReadSegmentSpeech(b *testing.B) {
	dir := b.TempDir()
	rows := make([]Utterance, 8000)
	for i := range rows {
		rows[i] = Utterance{ID: fmt.Sprintf("utt-%03d", i+1), T0: float64(i), T1: float64(i + 1), Speaker: "P1", Text: "Open the menu and save the settings"}
	}
	if err := session.WriteJSONL(filepath.Join(dir, session.TranscriptFile), rows); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if got, _, err := readInputs(dir, session.Manifest{}); err != nil || len(got) != len(rows) {
			b.Fatalf("read %d rows: %v", len(got), err)
		}
	}
}

func TestOutOfOrderMergeBuildsOnlyRequestedRows(t *testing.T) {
	const count = 4096
	events := make([]Interaction, count)
	for i := range events {
		events[i] = Interaction{T: int64(i + 1), Kind: "click"}
	}
	// Import appends a terminal record from the start of the session.
	// A freshness check can stop comparing after the very first row.
	events[count-1] = Interaction{T: 0, Kind: "terminal_output"}
	allocs := testing.AllocsPerRun(3, func() {
		r := mergeReader(0, nil, events)()
		if r == nil || r.T != 0 || r.ID != "ev-4096" {
			t.Fatalf("lost the original event number: %+v", r)
		}
	})
	if allocs > 32 {
		t.Fatalf("reading one entry from %d unordered inputs allocated %.0f objects", count, allocs)
	}
	if events[count-1].Kind != "terminal_output" {
		t.Error("reading sorted entries changed the source order")
	}
}

func BenchmarkMergeUnordered(b *testing.B) {
	const n = 30000
	events := make([]Interaction, n)
	for i := range events {
		// Two chronological runs cover the same period.
		events[i] = Interaction{T: int64(i % (n / 2)), Kind: "click"}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		next := mergeReader(0, nil, events)
		for j := 0; j < n; j++ {
			if next() == nil {
				b.Fatalf("stream ended at %d", j)
			}
		}
	}
}

func TestEventIDAllocatesOnlyTheResult(t *testing.T) {
	ids := make([]string, 1024)
	allocs := testing.AllocsPerRun(3, func() {
		for i := range ids {
			ids[i] = eventID(i + 1)
		}
	})
	for i, got := range ids {
		if want := fmt.Sprintf("ev-%03d", i+1); got != want {
			t.Fatalf("event %d: got %q, want %q", i+1, got, want)
		}
	}
	if allocs > float64(len(ids)+1) {
		t.Errorf("formatting %d event IDs allocated %.0f objects", len(ids), allocs)
	}
}
