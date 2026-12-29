package analyze

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
)

func BenchmarkValidateCitedQuote(b *testing.B) {
	entries := make([]timeline.Entry, maxEvidence)
	positions := make(map[string]int, len(entries))
	f := Finding{ID: "F-001", Type: "bug", Severity: 3, Quote: "Save did nothing"}
	for i := range entries {
		id := fmt.Sprintf("utt-%03d", i+1)
		positions[id] = i + 1
		entries[i] = timeline.Entry{ID: id, Src: "speech", Payload: map[string]any{"text": f.Quote}}
		f.Evidence = append(f.Evidence, id)
	}
	idx := indexTimeline(entries, positions)
	findings := []positioned{{finding: f, at: 1}}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if errs := validate(findings, idx); len(errs) != 0 {
			b.Fatal(errs)
		}
	}
}

func BenchmarkTimelineForIngest(b *testing.B) {
	dir := b.TempDir()
	var rows strings.Builder
	for i := 4095; i >= 0; i-- {
		fmt.Fprintf(&rows, `{"t":%d,"id":"utt-%03d","src":"speech","payload":{"text":"Save did nothing"}}`+"\n", i, i)
	}
	if err := os.WriteFile(filepath.Join(dir, session.TimelineFile), []byte(rows.String()), 0600); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		entries, positions, err := readTimeline(dir)
		if err != nil {
			b.Fatal(err)
		}
		idx := indexTimeline(entries, positions)
		if idx.start != 0 || idx.end != 4095 {
			b.Fatal("incorrect time span")
		}
	}
}

func BenchmarkIngestFindings(b *testing.B) {
	dir := b.TempDir()
	if err := os.WriteFile(filepath.Join(dir, session.TimelineFile), []byte(timelineFixture), 0600); err != nil {
		b.Fatal(err)
	}
	var findings []Finding
	for i := 0; i < 500; i++ {
		findings = append(findings, Finding{ID: fmt.Sprintf("F-%03d", i+1), Type: "bug", Severity: 3, T: 22, Quote: "I clicked save", Evidence: []string{"utt-004", "ev-003"}})
	}
	body, err := json.Marshal(findings)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Ingest(dir, bytes.NewReader(body), testProv); err != nil {
			b.Fatal(err)
		}
	}
}

func TestTimelineStatusMatchesFullReader(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, session.TimelineFile)
	var prefix strings.Builder
	for i := 1; i <= 32; i++ {
		fmt.Fprintf(&prefix, `{"t":%d,"src":"event","id":"ev-%d","payload":{"text":"Save"}}`+"\r\n\t\n", 32-i, i)
	}
	duplicate := `{"t":0,"src":"speech","id":"ev-2\u0000"}`
	unknown := `{"t":1,"src":"other"}`
	missing := `{"src":"speech"}`
	for _, tc := range []struct {
		name, text string
		ready      bool
	}{
		{"blank", " \t\n\u2003\n", false},
		{"unsorted", prefix.String(), true},
		{"no ID", prefix.String() + `{"t":1,"src":"event","payload":null}`, true},
		{"missing time", prefix.String() + missing, false},
		{"missing source", prefix.String() + `{"t":1}`, false},
		{"duplicate after display cleanup", prefix.String() + duplicate, false},
		{"payload number", prefix.String() + `{"t":1,"src":"event","payload":{"n":1e500}}`, false},
		{"end time", prefix.String() + `{"t":1,"src":"speech","payload":{"t1":1e35}}`, false},
		{"two values", prefix.String() + `{"t":1,"src":"event"} {}`, false},
		{"source before ID", prefix.String() + duplicate + "\n" + unknown, false},
		{"time before source", prefix.String() + unknown + "\n" + missing, false},
		{"syntax before time", prefix.String() + missing + "\n{", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(tc.text), 0o600); err != nil {
				t.Fatal(err)
			}
			want, wantErr := LoadTimeline(dir)
			ready, _, err := TimelineStatus(dir, session.Manifest{})
			if ready != tc.ready || ready != (len(want) > 0) || fmt.Sprint(err) != fmt.Sprint(wantErr) {
				t.Fatalf("status %v, %v vs %d entries, %v", ready, err, len(want), wantErr)
			}
		})
	}
}
