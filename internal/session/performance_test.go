package session

import (
	"bytes"
	"encoding/json"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestPlainTextDoesNotNeedScratchStorage(t *testing.T) {
	plain := strings.Repeat("Alice presses Save. ", 32)
	lines := strings.Repeat("Checking the microphone\n", 24)
	for _, tc := range []struct {
		name string
		run  func()
	}{
		{"inline", func() { SafeInline(plain) }},
		{"lines", func() { SafeTextLines(lines) }},
		{"code", func() { CodeRendersEmpty("Save `draft`") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if n := testing.AllocsPerRun(20, tc.run); n != 0 {
				t.Fatalf("plain text allocated %.0f temporary objects", n)
			}
		})
	}
}

type countingTail struct {
	io.ReaderAt
	bytesRead int
}

func (r *countingTail) ReadAt(p []byte, off int64) (int, error) {
	n, err := r.ReaderAt.ReadAt(p, off)
	r.bytesRead += n
	return n, err
}

func TestCheckFramingStopsAtNearbyNewline(t *testing.T) {
	const tail = "\n{\"kind\":\"finding\"}"
	input := strings.Repeat(" ", MaxJSONLLine) + tail
	r := &countingTail{ReaderAt: strings.NewReader(input)}
	separator, err := checkFraming(r, int64(len(input)), Append{Record: []byte("{}")})
	if err != nil || !separator {
		t.Fatalf("separator=%v err=%v", separator, err)
	}
	if r.bytesRead > 8192 {
		t.Errorf("read %d bytes to find newline %d bytes from EOF", r.bytesRead, len(tail))
	}
}

func TestCheckFramingLastAllowedDelimiter(t *testing.T) {
	for _, n := range []int{4095, 4096, 4097, MaxJSONLLine - 1, MaxJSONLLine} {
		data := strings.Repeat(" ", MaxJSONLLine) + "\n" + strings.Repeat("x", n)
		separator, err := checkFraming(strings.NewReader(data), int64(len(data)), Append{})
		if (err == nil && !separator) || (err == nil) != (n < MaxJSONLLine) {
			t.Fatalf("tail %d, separator=%v, err=%v", n, separator, err)
		}
	}
}

func TestAnswerRowLimit(t *testing.T) {
	full := strings.Repeat("{},", 999) + "{}"
	for _, field := range []string{"findings", "tests", "refs"} {
		for _, prefix := range []string{"", `{"` + field + `":`} {
			suffix := ""
			if prefix != "" {
				suffix = "}"
			}
			valid := prefix + "[" + full + "]" + suffix
			rows, _, err := ReadAnswer(strings.NewReader(valid), field, field)
			if err != nil || len(rows) != 1000 {
				t.Fatalf("%s at capacity: got %d rows, %v", field, len(rows), err)
			}
			for _, over := range []string{",{}]", ",{},"} {
				// Refuse before allocating more records or parsing any tail.
				rows, _, err := ReadAnswer(strings.NewReader(prefix+"["+full+over+suffix), field, field)
				if err == nil || !strings.Contains(err.Error(), "exceeding the limit of 1000") || rows != nil {
					t.Errorf("%s: returned %d rows, want a count refusal, got %v", field, len(rows), err)
				}
			}
			if _, _, err := ReadAnswer(strings.NewReader(valid+" {}"), field, field); err == nil {
				t.Errorf("%s: accepted trailing data", field)
			}
		}
	}
}

func TestAnswerRowsShareOneBoundedInput(t *testing.T) {
	input := "{\"tests\": [ \n" + strings.Repeat("{}, \t\n", 511) + "123 ]}"
	allocs := testing.AllocsPerRun(3, func() {
		rows, _, err := ReadAnswer(strings.NewReader(input), "tests", "tests")
		if err != nil || len(rows) != 512 || string(rows[0]) != "{}" || string(rows[511]) != "123" {
			t.Fatalf("wrong records in answer containing whitespace: %d rows, %v", len(rows), err)
		}
	})
	if allocs >= 128 {
		t.Fatalf("allocating per record: %.0f allocations for 512 rows", allocs)
	}
	rows, _, err := ReadAnswer(strings.NewReader(`[{},{"id":"second"}]`), "tests", "tests")
	if err != nil || len(rows) != 2 {
		t.Fatal("missing rows", err)
	}
	rows[0] = append(rows[0], "extra"...)
	if string(rows[1]) != `{"id":"second"}` {
		t.Fatal("appending to the first record overwrote the second")
	}
}

func BenchmarkRejectAnswerRows(b *testing.B) {
	input := "[" + strings.Repeat("{},", 50000) + "{}]"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ReadAnswer(strings.NewReader(input), "findings", "findings")
	}
}

func TestAnswerStringsCountBeforeMaterializing(t *testing.T) {
	var list = AnswerStrings{Limit: 2}
	large := []byte(`[` + strings.Repeat(`"x",`, 50000) + `"x"]`)
	if err := json.Unmarshal(large, &list); err != nil || list.OverLimit != 50001 || list.Values != nil {
		t.Fatalf("oversized list: %v, %d counted, %d retained", err, list.OverLimit, len(list.Values))
	}
	if err := json.Unmarshal([]byte(`["one, two, three","four"]`), &list); err != nil || list.OverLimit != 0 ||
		!reflect.DeepEqual(list.Values, []string{"one, two, three", "four"}) {
		t.Fatalf("commas in a valid list: %v, %+v", err, list)
	}
	for _, raw := range []string{`["x",3]`, `["x","y",{"step":1}]`, `[["x"],"y","z"]`} {
		if err := json.Unmarshal([]byte(raw), &list); err == nil {
			t.Errorf("accepted a non-string item in %s", raw)
		}
	}
}

func TestAnswerPreservesRecordsAcrossDecoderReads(t *testing.T) {
	first := `{"id":"first"}`
	last := `{"id":"` + strings.Repeat("x", 8192) + `"}`
	input := `{"tests":[` + first + ",null," + last + `],"notes":[1,2],"rubric":"sample"}`
	rows, rubric, err := ReadAnswer(strings.NewReader(input), "tests", "test drafts")
	if err != nil || rubric != "sample" || len(rows) != 3 || string(rows[0]) != first || string(rows[1]) != "null" || string(rows[2]) != last {
		t.Fatalf("wrong answer: %d rows, rubric=%q, err=%v", len(rows), rubric, err)
	}
	for _, invalid := range []string{`{"tests":null}`, `{"tests":{}}`, `{"tests":[],"tests":[]}`, `{"tests":[{} }`, `{"tests":[]}[]`} {
		if _, _, err := ReadAnswer(strings.NewReader(invalid), "tests", "test drafts"); err == nil {
			t.Errorf("accepted %s", invalid)
		}
	}
}

func TestAnswerKeyCheckIncludesObjectsInArrays(t *testing.T) {
	var dst struct {
		Steps []struct{ Title string }
	}
	raw := []byte(`{"steps":[{"title":"{ok}"},{"Title":"one","tit\u006ce":"two"}]}`)
	if err := DecodeAnswerRecord(raw, &dst); err == nil || !strings.Contains(err.Error(), "duplicate field") {
		t.Fatalf("missing duplicate field diagnostic: %v", err)
	}
}

func TestReadJSONLSkewedRecordSizes(t *testing.T) {
	rows := make([]string, 701)
	rows[700] = strings.Repeat("x", 256<<10)
	path := filepath.Join(t.TempDir(), TimelineFile)
	if err := WriteJSONL(path, rows); err != nil {
		t.Fatal(err)
	}
	got, err := ReadJSONL[string](path)
	if err != nil || len(got) != len(rows) || got[700] != rows[700] {
		t.Fatalf("read %d rows: %v", len(got), err)
	}
	if cap(got) > 4*len(got) {
		t.Fatalf("reserved %d slots for %d rows", cap(got), len(got))
	}
}

func BenchmarkSessionText(b *testing.B) {
	plain := strings.Repeat("Alice presses Save. ", 32)
	lines := strings.Repeat("Checking the microphone\n", 24)
	tag := "[data-testid=`settings-save`] .primary"
	for _, tc := range []struct {
		name string
		run  func()
	}{
		{"Printable", func() { SafeText(plain) }},
		{"Inline", func() { SafeInline(plain) }},
		{"Multiline", func() { SafeTextLines(lines) }},
		{"Presence", func() { CodeRendersEmpty(tag) }},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				tc.run()
			}
		})
	}
}

func TestWriteJSONLDoesNotCopyEveryRow(t *testing.T) {
	type record struct {
		ID   string `json:"id"`
		Text string `json:"text"`
	}
	rows := make([]record, 2048)
	for i := range rows {
		rows[i] = record{"utt", "Alice chooses Save"}
	}
	// The race detector deliberately drops some of encoding/json's pooled
	// buffers. Measure the encoder in this build to isolate extra row copies.
	direct := testing.AllocsPerRun(3, func() {
		enc := jsonlEncoder(io.Discard)
		for i := range rows {
			if err := enc.Encode(&rows[i]); err != nil {
				t.Fatal(err)
			}
		}
	})
	path := filepath.Join(t.TempDir(), TranscriptFile)
	allocs := testing.AllocsPerRun(3, func() {
		if err := WriteJSONL(path, rows); err != nil {
			t.Fatal(err)
		}
	})
	if allocs-direct >= float64(len(rows))/2 {
		t.Errorf("%.0f allocations above direct encoding for %d plain rows", allocs-direct, len(rows))
	}
	got, err := ReadJSONL[record](path)
	if err != nil || len(got) != len(rows) || got[len(rows)-1] != rows[len(rows)-1] {
		t.Fatalf("round trip: %d rows, err=%v", len(got), err)
	}
}

func TestReadPlainJSONLBoundsShortRowAllocations(t *testing.T) {
	type row struct{ N int }
	const count = 1024
	path := filepath.Join(t.TempDir(), TimelineFile)
	if err := os.WriteFile(path, []byte(strings.Repeat("{\"N\":42}\n", count)), 0600); err != nil {
		t.Fatal(err)
	}
	line := []byte(`{"N":42}`)
	var dst row
	direct := testing.AllocsPerRun(3, func() {
		for range count {
			if err := json.Unmarshal(line, &dst); err != nil {
				t.Fatal(err)
			}
		}
	})
	allocs := testing.AllocsPerRun(3, func() {
		rows, err := ReadPlainJSONL[row](path)
		if err != nil || len(rows) != count || rows[count-1].N != 42 {
			t.Fatalf("rows=%d, err=%v", len(rows), err)
		}
	})
	// The v1 decoder needs about four allocations per numeric row. Its
	// successor can unmarshal without any. Bound both the total and the
	// overhead above this build's decoder (including race-mode pool drops).
	if allocs > min(2*count, direct+count/4) {
		t.Errorf("reader allocated %.0f objects for %d short rows, direct decoding %.0f", allocs, count, direct)
	}
}

func TestReadPlainJSONLMatchesReadJSONL(t *testing.T) {
	type row struct {
		T       *float64
		Payload map[string]any
	}
	path := filepath.Join(t.TempDir(), TimelineFile)
	const good = "\t{\"t\":1,\"payload\":{\"kind\":\"click\"}}  \r\n"
	prefix := strings.Repeat(good, 32) + "\n\u2003\n"
	for _, last := range []string{
		good, `{} {}`, `{}x`, `{"t":` + " \t ", ` {"t":"bad"}`, `{"payload":{"n":1e500}}`,
		"{}\u00a0", "\u2003{}", strings.Repeat(" ", 1024) + good + good,
	} {
		if err := os.WriteFile(path, []byte(prefix+last), 0600); err != nil {
			t.Fatal(err)
		}
		got, err := ReadPlainJSONL[row](path)
		want, wantErr := ReadJSONL[row](path)
		if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(err, wantErr) {
			t.Fatalf("last row %.48q: got %d rows, %v, want %d rows, %v", last, len(got), err, len(want), wantErr)
		}
	}
}

type countedJSONField struct{}

var jsonFieldCalls int

func (*countedJSONField) UnmarshalJSON([]byte) error {
	jsonFieldCalls++
	return nil
}

func TestReadJSONLChecksWholeLineBeforeCallbacks(t *testing.T) {
	type row struct{ Field countedJSONField }
	path := filepath.Join(t.TempDir(), TimelineFile)
	data := strings.Repeat("{\"Field\":1}\n", 32) + `{"Field":1}{}`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	jsonFieldCalls = 0
	if _, err := ReadJSONL[row](path); err == nil || jsonFieldCalls != 32 {
		t.Fatalf("unmarshal calls=%d, err=%v", jsonFieldCalls, err)
	}
}

func BenchmarkSessionIO(b *testing.B) {
	dir := b.TempDir()
	large := strings.Repeat("Save the recording. ", 16384)
	path := filepath.Join(dir, TimelineFile)
	type entry struct {
		T    float64 `json:"t"`
		ID   string  `json:"id"`
		Src  string  `json:"src"`
		Text string  `json:"text"`
	}
	rows := make([]entry, 8192)
	for i := range rows {
		rows[i] = entry{float64(i), "ev-001", "event", "Save settings"}
	}
	if err := WriteJSONL(path, rows); err != nil {
		b.Fatal(err)
	}
	b.Run("Measure", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := EncodedLen(large); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Write", func(b *testing.B) {
		dst := filepath.Join(dir, "out.jsonl")
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if err := WriteJSONL(dst, []string{large}); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("WriteMany", func(b *testing.B) {
		dst := filepath.Join(dir, "many.jsonl")
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if err := WriteJSONL(dst, rows); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Read", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if got, err := ReadJSONL[entry](path); err != nil || len(got) != len(rows) {
				b.Fatalf("read %d rows: %v", len(got), err)
			}
		}
	})
	b.Run("ReadPlain", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if got, err := ReadPlainJSONL[entry](path); err != nil || len(got) != len(rows) {
				b.Fatalf("read %d rows: %v", len(got), err)
			}
		}
	})
	b.Run("ShortFile", func(b *testing.B) {
		data := []byte("{\"kind\":\"finding\"}\n")
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := HoldsRecordKind(bytes.NewReader(data), FindingsFile, "verdict"); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("MixedRows", func(b *testing.B) {
		mixed := append(rows[:300:300], entry{Text: strings.Repeat("x", 2<<20)})
		path := filepath.Join(dir, "mixed.jsonl")
		if err := WriteJSONL(path, mixed); err != nil {
			b.Fatal(err)
		}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			got, err := ReadJSONL[entry](path)
			if err != nil || len(got) != len(mixed) {
				b.Fatalf("read %d rows: %v", len(got), err)
			}
		}
	})
	b.Run("AppendTail", func(b *testing.B) {
		input := strings.Repeat(" ", MaxJSONLLine) + "\n{}"
		r := strings.NewReader(input)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, err := checkFraming(r, int64(len(input)), Append{}); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("ReadAnswer", func(b *testing.B) {
		doc, err := json.Marshal(map[string]any{"findings": rows[:MaxAnswerRows]})
		if err != nil {
			b.Fatal(err)
		}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, _, err := ReadAnswer(bytes.NewReader(doc), "findings", "findings"); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Metadata", func(b *testing.B) {
		doc := []byte(`{"findings":[],"notes":"` + large + `"}`)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, _, err := ReadAnswer(bytes.NewReader(doc), "findings", "findings"); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("RecordKeys", func(b *testing.B) {
		type draft struct {
			Title string   `json:"title"`
			Steps []string `json:"steps"`
		}
		input := []byte(`{"title":"Save a change","steps":["Open settings","Choose a name","Save","Reload","Check the name"]}`)
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var d draft
			if err := DecodeAnswerRecord(input, &d); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Manifest", func(b *testing.B) {
		if err := SaveManifest(dir, Manifest{Session: "session", Notes: large}); err != nil {
			b.Fatal(err)
		}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, err := LoadManifest(dir); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func TestReadFileNoFollowUsesOnlyOneProbeByte(t *testing.T) {
	path := filepath.Join(t.TempDir(), ManifestFile)
	for _, size := range []int{0, 87, 512, 4097} {
		content := bytes.Repeat([]byte("a"), size)
		if err := os.WriteFile(path, content, 0600); err != nil {
			t.Fatal(err)
		}
		got, err := ReadFileNoFollow(path, size)
		if err != nil || !bytes.Equal(got, content) {
			t.Fatalf("%d-byte read: %v, got %d bytes", size, err, len(got))
		}
		if cap(got) > size+1 {
			t.Errorf("reserved %d bytes for %d-byte file and a one-byte probe", cap(got), size)
		}
		if got, err := ReadFileNoFollow(path, math.MaxInt); err != nil || !bytes.Equal(got, content) {
			t.Fatalf("read with largest limit: %v", err)
		}
		if size > 0 {
			if _, err := ReadFileNoFollow(path, size-1); err != ErrFileTooLarge {
				t.Fatalf("oversize read: %v", err)
			}
		}
	}
}
