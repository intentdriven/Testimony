package timeline

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/session"
)

func TestCheckImportSizeUsesMergeDefaultForMissingEnd(t *testing.T) {
	dir := t.TempDir()
	u := Utterance{ID: "utt-001", T0: -123.45, T1: -123.45, Text: "x"}
	n, err := session.EncodedLen(SpeechEntry(u))
	if err != nil {
		t.Fatal(err)
	}
	// The wrapped entry is one byte too large only when the missing end
	// defaults to the negative start, as it does during merge.
	raw := rawUtterance{ID: u.ID, T0: &u.T0, Text: strings.Repeat("x", session.MaxJSONLLine-n+2)}
	if err := session.WriteJSONL(filepath.Join(dir, session.TranscriptFile), []rawUtterance{raw}); err != nil {
		t.Fatal(err)
	}
	if err := CheckImportSize(dir, 0, nil, nil); err == nil || !strings.Contains(err.Error(), "line limit") {
		t.Fatalf("want oversized speech entry, got %v", err)
	}
}

func TestCheckSizeCountsEventIDsAcrossGroups(t *testing.T) {
	const t0 = 1_700_000_000_000
	prior := make([]Interaction, 999)
	for i := range prior {
		prior[i] = Interaction{T: t0, Kind: "click"}
	}
	rec := Interaction{T: t0, Kind: "terminal_output", Text: "x"}
	n, err := session.EncodedLen(EventEntry(rec, t0))
	if err != nil {
		t.Fatal(err)
	}
	// ev-1000 is a byte longer than the placeholder. Reach the limit exactly.
	rec.Text = strings.Repeat("x", session.MaxJSONLLine-n)
	if err := checkSize(t0, nil, prior, []Interaction{rec}); err != nil {
		t.Fatal(err)
	}
	rec.Text += "x"
	if err := checkSize(t0, nil, prior, []Interaction{rec}); err == nil {
		t.Fatal("ev-1000 takes the new event over the line limit")
	}
}
