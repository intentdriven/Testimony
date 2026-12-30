package drafttests

import (
	"encoding/json"
	"slices"
	"sort"

	"github.com/intentdriven/Testimony/internal/analyze"
	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
)

// Window returns an independent slice around a single finding. For multiple
// findings use Windows to share the evidence lookup.
func Window(entries []timeline.Entry, f analyze.Finding, window float64) []timeline.Entry {
	return slices.Clone(Windows(entries, []analyze.Finding{f}, window)[0])
}

type evidenceSpan struct {
	lo, hi float64
	found  bool
}

func (s *evidenceSpan) include(lo, hi float64) {
	if !s.found || lo < s.lo {
		s.lo = lo
	}
	if !s.found || hi > s.hi {
		s.hi = hi
	}
	s.found = true
}

// Windows returns one read-only slice per finding in input order. Each slice
// includes speech and events from the earliest cited start minus window to the
// latest cited end plus window, inclusive. A negative window narrows the span.
// Unresolved evidence falls back to the finding's own time.
func Windows(entries []timeline.Entry, findings []analyze.Finding, window float64) [][]timeline.Entry {
	return windows(entries, findings, window, false)
}

// EventWindowsInPlace uses speech to locate cited spans but returns only
// the events inside them. It consumes entries, reusing the timeline storage.
func EventWindowsInPlace(entries []timeline.Entry, findings []analyze.Finding, window float64) [][]timeline.Entry {
	return windows(entries, findings, window, true)
}

func windows(entries []timeline.Entry, findings []analyze.Finding, window float64, eventsOnly bool) [][]timeline.Entry {
	// analyze.LoadTimeline already returns chronological entries. Preserve
	// simultaneous event order. Only EventWindowsInPlace may consume the input.
	less := func(i, j int) bool { return entries[i].T < entries[j].T }
	if !sort.SliceIsSorted(entries, less) {
		entries = slices.Clone(entries)
		timeline.SortByTime(entries)
	}

	// Index just the cited IDs, in the same form analyze validates. A long
	// timeline may contain many more entries than any finding cites.
	cited := make(map[string]evidenceSpan, len(findings))
	for _, f := range findings {
		for _, raw := range f.Evidence {
			if id := session.SafeText(raw); id != "" {
				cited[id] = evidenceSpan{}
			}
		}
	}
	for _, e := range entries {
		id := session.SafeText(e.ID)
		if span, ok := cited[id]; ok {
			span.include(e.T, timeline.SpeechEnd(e))
			cited[id] = span
		}
	}

	// Resolve all citations first. A single utterance can anchor many
	// findings, none of which needs to walk its speech again for steps.
	if eventsOnly {
		entries = slices.DeleteFunc(entries, func(e timeline.Entry) bool { return e.Src != "event" })
	}
	out := make([][]timeline.Entry, len(findings))
	for i, f := range findings {
		var bounds evidenceSpan
		for _, id := range f.Evidence {
			if s := cited[session.SafeText(id)]; s.found {
				bounds.include(s.lo, s.hi)
			}
		}
		if !bounds.found {
			bounds.lo, bounds.hi = f.T, f.T
		}
		start, end := timeline.WindowBounds(bounds.lo, bounds.hi, window)
		lo := sort.Search(len(entries), func(i int) bool { return entries[i].T >= start })
		hi := sort.Search(len(entries), func(i int) bool { return entries[i].T > end })
		if lo < hi {
			out[i] = entries[lo:hi:hi]
		}
	}
	return out
}

// WindowEstimate bounds the initial output reservation using typical header
// and entry sizes in bytes. Disjoint chronological windows need no cache.
func WindowEstimate(windows [][]timeline.Entry, header, entry int) (size int, mayOverlap bool) {
	var last *timeline.Entry
	for _, window := range windows {
		size = min(session.MaxJSONLBytes, size+header+entry*len(window))
		if mayOverlap || len(window) == 0 {
			continue
		}
		if last != nil && window[0].T <= last.T {
			mayOverlap = true
		}
		last = &window[len(window)-1]
	}
	return size, mayOverlap
}

// WindowWriter returns a function that appends one of Windows' read-only
// slices as JSONL. Both requests can show the same event many times. Reuse
// its rendered bytes in the growing request, keyed by position rather than
// the optional entry ID. The caller may append to out but must not reset it.
func WindowWriter(out *session.ModelDocument, windows [][]timeline.Entry) func(int) error {
	type span struct{ start, end int }
	var written map[*timeline.Entry]span
	estimate, mayOverlap := WindowEstimate(windows, 256, 128)
	if mayOverlap {
		written = make(map[*timeline.Entry]span)
	}
	out.Grow(estimate)
	return func(i int) error {
		window := windows[i]
		for j := range window {
			if err := out.Err(); err != nil {
				return err
			}
			e := &window[j]
			if s, ok := written[e]; ok {
				out.WriteString(out.String()[s.start:s.end])
				continue
			}
			line, err := json.Marshal(e.ForDisplay())
			if err != nil {
				return err
			}
			start := out.Len()
			out.WriteString(session.SafeText(string(line)))
			out.WriteByte('\n')
			if written != nil {
				written[e] = span{start, out.Len()}
			}
		}
		return out.Err()
	}
}
