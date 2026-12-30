package timeline

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/intentdriven/Testimony/internal/session"
)

// ScanForStatus visits the saved entries once under the pipeline lock.
// It also reports whether a newer input would change the timeline. A
// timestamp alone is inconclusive after a copy or an identical re-import.
func ScanForStatus(dir string, man session.Manifest, visit func(Entry, int)) (bool, error) {
	path := filepath.Join(dir, session.TimelineFile)
	saved, err := os.Lstat(path)
	if err != nil || !saved.Mode().IsRegular() || saved.Size() == 0 {
		return false, ScanEntries(dir, visit)
	}
	newer := func(name string) (bool, error) {
		info, err := os.Lstat(filepath.Join(dir, name))
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		// Changing the session anchor moves every interaction while
		// leaving the stored epoch milliseconds untouched. Speech is
		// already session-relative, so it needs no manifest comparison.
		if name == session.InteractionsFile && !info.ModTime().After(saved.ModTime()) {
			info, err = os.Lstat(filepath.Join(dir, session.ManifestFile))
			if err != nil {
				return false, err
			}
		}
		return info.ModTime().After(saved.ModTime()), nil
	}
	speech, err := newer(session.TranscriptFile)
	if err != nil {
		return false, err
	}
	events, err := newer(session.InteractionsFile)
	if err != nil {
		return false, err
	}
	if !speech && !events {
		return false, ScanEntries(dir, visit)
	}

	utts, ints, err := readInputs(dir, man)
	if err != nil {
		return false, err
	}
	// An empty source cannot establish that an independently supplied
	// timeline needs replacing. Only compare streams with records.
	var compareSpeech []Utterance
	var compareEvents []Interaction
	if speech {
		compareSpeech = utts
	}
	if events {
		compareEvents = ints
	}
	if len(compareSpeech)+len(compareEvents) == 0 {
		return false, ScanEntries(dir, visit)
	}
	next := mergeReader(man.T0EpochMS, compareSpeech, compareEvents)
	changed := false
	err = ScanEntries(dir, func(e Entry, n int) {
		visit(e, n)
		if changed || (e.Src == "speech" && len(compareSpeech) == 0) || (e.Src == "event" && len(compareEvents) == 0) {
			return
		}
		want := next()
		changed = want == nil || !want.matches(e)
	})
	if err != nil || (!changed && next() == nil) {
		return false, err
	}
	if err := checkSize(man.T0EpochMS, utts, ints); err != nil {
		return false, err
	}
	return true, nil
}

// Compare the fields used by merge and report, ignoring annotations and
// JSON formatting. A missing speech end means the start, even before zero.
func (want MergedEntry) matches(got Entry) bool {
	if got.T != want.T || got.ID != want.ID || got.Src != want.Src {
		return false
	}
	field := func(name string) string {
		s, _ := got.Payload[name].(string)
		return s
	}
	if e, ok := want.Payload.(eventPayload); ok {
		return e.Kind == field("kind") && e.Text == field("text") &&
			e.Route == field("route") && e.Selector == field("selector") && e.Value == field("value")
	}
	s := want.Payload.(speechPayload)
	words, _ := got.Payload["words"].([]any)
	if s.Speaker != field("speaker") || s.T1 != SpeechEnd(got) ||
		s.Text != field("text") || len(s.Words) != len(words) {
		return false
	}
	for i, w := range s.Words {
		word, _ := words[i].(map[string]any)
		if w.W != word["w"] || w.T != word["t"] {
			return false
		}
	}
	return true
}
