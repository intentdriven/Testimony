package timeline

import (
	"fmt"
	"path/filepath"

	"github.com/intentdriven/Testimony/internal/session"
)

// EventIDGrowth accounts for the extra digits beyond EventEntry's "ev-001"
// placeholder at the given one-based event position.
func EventIDGrowth(nth int64) int64 {
	var extra int64
	for nth >= 1000 {
		extra++
		nth /= 10
	}
	return extra
}

// CheckImportSize measures the imported records alongside any readable
// transcript. Merge diagnoses malformed existing streams independently.
func CheckImportSize(dir string, t0 int64, prior, records []Interaction) error {
	path := filepath.Join(dir, session.TranscriptFile)
	utts, ids, _ := checkedUtterances(path)
	if err := checkEventIDs(path, ids, prior, records); err != nil {
		return err
	}
	return checkSize(t0, utts, prior, records)
}

// CheckTranscriptionSize includes any readable interactions in the budget.
// As with import, a pre-existing unreadable stream is for merge to diagnose.
func CheckTranscriptionSize(dir string, man session.Manifest, utts []Utterance) error {
	path := filepath.Join(dir, session.InteractionsFile)
	var events []Interaction
	t0, err := man.T0()
	if err == nil {
		events, _ = checkedInteractions(path, man)
	}
	return checkSize(t0, utts, events)
}

// checkSize measures the merged timeline before import or transcribe replaces
// its inputs. Count interaction groups in file order to match the IDs assigned
// by Merge, without retaining or sorting another complete timeline.
func checkSize(t0 int64, utts []Utterance, groups ...[]Interaction) error {
	total := 0
	measure := session.NewJSONLSizer[MergedEntry]()
	for i, u := range utts {
		if u.T1 < u.T0 {
			u.T1 = u.T0 // merge clamps an inverted span to its start
		}
		n, err := measure(SpeechEntry(u))
		if err != nil {
			return fmt.Errorf("utterance %d: %w", i+1, err)
		}
		if n > session.MaxJSONLLine {
			return fmt.Errorf("utterance %d's timeline entry encodes to %d bytes, over the %d-byte %w", i+1, n, session.MaxJSONLLine, session.ErrJSONLLineLimit)
		}
		total += n
		if total > session.MaxJSONLBytes {
			return timelineSizeError()
		}
	}
	var nth int64
	for _, records := range groups {
		for _, rec := range records {
			nth++
			n, err := measure(EventEntry(rec, t0))
			if err != nil {
				return err
			}
			n += int(EventIDGrowth(nth))
			if n > session.MaxJSONLLine {
				return fmt.Errorf("interaction %d's timeline entry encodes to %d bytes, over the %d-byte %w", nth, n, session.MaxJSONLLine, session.ErrJSONLLineLimit)
			}
			total += n
			if total > session.MaxJSONLBytes {
				return timelineSizeError()
			}
		}
	}
	return nil
}

func timelineSizeError() error {
	return fmt.Errorf("merged %s would exceed its %d-byte %w; use a shorter recording or start a fresh session", session.TimelineFile, session.MaxJSONLBytes, session.ErrJSONLFileLimit)
}
