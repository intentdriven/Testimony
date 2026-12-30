// Package timeline merges a session's speech transcript and interaction
// stream into a single, session-relative timeline (timeline.jsonl) — the one
// artefact the analysis layer consumes.
package timeline

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/Testimony/internal/session"
)

// Utterance is one line of transcript.jsonl. Times are session-relative
// seconds (WhisperX audio time, assuming audio capture starts at t0).
type Utterance struct {
	ID      string  `json:"id"`
	T0      float64 `json:"t0"`
	T1      float64 `json:"t1"`
	Speaker string  `json:"speaker,omitempty"`
	Text    string  `json:"text"`
	Words   []Word  `json:"words,omitempty"`
}

// rawUtterance is how a transcript.jsonl record is decoded before it is
// trusted. Its T0 and T1 are pointers so that an absent "t0" stays
// distinguishable from a genuine 0, exactly as rawInteraction's T is: an
// utterance that begins the moment capture starts legitimately carries t0 equal
// to 0, so a value-typed field cannot tell that record apart from one whose
// "t0" the transcript never named. The same distinction applies to the
// optional word alignment. A missing start does not mean a word at zero.
type rawUtterance struct {
	ID      string    `json:"id"`
	T0      *float64  `json:"t0"`
	T1      *float64  `json:"t1"`
	Speaker string    `json:"speaker,omitempty"`
	Text    string    `json:"text"`
	Words   []rawWord `json:"words,omitempty"`
}

type rawWord struct {
	W string   `json:"w"`
	T *float64 `json:"t"`
}

// Word is one aligned word inside an utterance: its text and start time in
// session-relative seconds (docs/reference/session-directory.md).
type Word struct {
	W string  `json:"w"`
	T float64 `json:"t"`
}

// Aligned reports whether a timed word is usable on the session clock.
// An unusable alignment costs word-level detail only, never utterance text.
func (w Word) Aligned() bool {
	return math.Abs(w.T) <= maxUtteranceSeconds && strings.TrimSpace(session.SafeText(w.W)) != ""
}

// Interaction is one line of interactions.jsonl as captured in the browser
// (or another instrumented surface). T is epoch milliseconds.
type Interaction struct {
	T        int64  `json:"t"`
	Kind     string `json:"kind"`
	Selector string `json:"selector,omitempty"`
	Text     string `json:"text,omitempty"`
	Value    string `json:"value,omitempty"`
	Route    string `json:"route,omitempty"`
}

// rawInteraction is how an interactions.jsonl record is decoded before it is
// trusted. Its T is a pointer so that an absent "t" stays distinguishable from a
// genuine 0: an interaction captured at exactly t0 legitimately carries t equal
// to the anchor, so a value-typed field cannot tell the two apart and a
// required-field check on it would either reject honest records or admit
// malformed ones. Everything else mirrors Interaction.
type rawInteraction struct {
	T        *int64 `json:"t"`
	Kind     string `json:"kind"`
	Selector string `json:"selector,omitempty"`
	Text     string `json:"text,omitempty"`
	Value    string `json:"value,omitempty"`
	Route    string `json:"route,omitempty"`
}

// Entry is one line of timeline.jsonl: a speech or event item on the shared
// session-relative clock.
type Entry row[float64, map[string]any]

// MergedEntry is the row produced by merge and measured by capture,
// import and transcription. Generated payloads have known fields, while
// a timeline read back from disk may also carry additional keys.
type MergedEntry row[float64, any]

type row[Time, P any] struct {
	T       Time   `json:"t"`
	Src     string `json:"src"` // "speech" | "event"
	ID      string `json:"id"`
	Payload P      `json:"payload"`
}

// Preserve the JSON map key order without sorting a map for each row.
type eventPayload struct {
	Kind     string `json:"kind"`
	Route    string `json:"route,omitempty"`
	Selector string `json:"selector,omitempty"`
	Text     string `json:"text,omitempty"`
	Value    string `json:"value,omitempty"`
}

type speechPayload struct {
	Speaker string  `json:"speaker"`
	T1      float64 `json:"t1"`
	Text    string  `json:"text"`
	Words   []Word  `json:"words,omitempty"`
}

// rawEntry is how a timeline.jsonl record is decoded before it is trusted.
// Its T is a pointer, unlike Entry's, so that an absent "t" stays
// distinguishable from a genuine 0 — an entry legitimately opening the
// session carries t equal to 0, so a value-typed field cannot tell that
// record apart from one whose "t" the file never named. Everything else
// mirrors Entry.
type rawEntry row[*float64, map[string]any]

// UtteranceID numbers generated speech records from one, as in utt-001.
func UtteranceID(ordinal int) string { return evidenceID("utt-", ordinal) }

func eventID(ordinal int) string { return evidenceID("ev-", ordinal) }

// Both streams use at least three digits. Append to a local buffer so
// larger ordinals do not require a second allocation per row.
func evidenceID(prefix string, ordinal int) string {
	var buf [24]byte // prefix and a decimal int64
	id := append(buf[:0], prefix...)
	if ordinal < 100 {
		id = append(id, '0')
	}
	if ordinal < 10 {
		id = append(id, '0')
	}
	return string(strconv.AppendInt(id, int64(ordinal), 10))
}

// timeOrder returns original row positions in chronological order.
// Ordered streams need no index. A stable sort preserves ties.
func timeOrder(n int, byTime func(i, j int) int) []int {
	for i := 1; i < n; i++ {
		if byTime(i-1, i) <= 0 {
			continue
		}
		order := make([]int, n)
		for j := range order {
			order[j] = j
		}
		slices.SortStableFunc(order, byTime)
		return order
	}
	return nil
}

// mergeReader returns one row at a time for publishing and comparison.
// Speech wins ties. Event IDs always refer to input positions, including
// when an import appends earlier events. The pointer is valid until the
// next call. A nil result marks the end.
func mergeReader(t0 int64, utts []Utterance, ints []Interaction) func() *MergedEntry {
	speech := timeOrder(len(utts), func(i, j int) int { return cmp.Compare(utts[i].T0, utts[j].T0) })
	events := timeOrder(len(ints), func(i, j int) int { return cmp.Compare(ints[i].T, ints[j].T) })
	var entry MergedEntry
	u, e := 0, 0
	return func() *MergedEntry {
		ui, ei := u, e
		if u < len(speech) {
			ui = speech[u]
		}
		if e < len(events) {
			ei = events[e]
		}
		if u < len(utts) && (e == len(ints) || utts[ui].T0 <= eventTime(ints[ei], t0)) {
			entry = SpeechEntry(utts[ui])
			u++
		} else if e < len(ints) {
			entry = EventEntry(ints[ei], t0)
			entry.ID = eventID(ei + 1)
			e++
		} else {
			return nil
		}
		return &entry
	}
}

func eventTime(rec Interaction, t0EpochMS int64) float64 {
	return float64(rec.T-t0EpochMS) / 1000.0
}

// EventEntry returns the timeline entry Merge would give rec on its
// own. It exists so a capture-time size guard can measure the record demo is
// about to persist by the same shape merge later writes to timeline.jsonl:
// the wrapped entry (t rebased to session-relative seconds, a src/id/payload
// envelope added) is not the same byte string as rec, and can be larger, so a
// guard that only measures rec can accept a record merge will later refuse.
// The id this assigns ("ev-001") is a placeholder — the real ordinal depends
// on rec's position among every interaction in the merged session, which a
// capture-time guard cannot know — so a caller sizing this entry should treat
// the result as a lower bound and leave headroom for the ordinal to grow.
func EventEntry(rec Interaction, t0EpochMS int64) MergedEntry {
	return MergedEntry{
		T:   eventTime(rec, t0EpochMS),
		Src: "event",
		ID:  "ev-001",
		Payload: eventPayload{
			Kind:     rec.Kind,
			Route:    rec.Route,
			Selector: rec.Selector,
			Text:     rec.Text,
			Value:    rec.Value,
		},
	}
}

// SpeechEntry is EventEntry's utterance counterpart: the timeline entry
// Merge would give u on its own, with u's own id carried through
// unchanged (Merge never regenerates a speech entry's id, unlike an
// event's).
func SpeechEntry(u Utterance) MergedEntry {
	return MergedEntry{
		T:   u.T0,
		Src: "speech",
		ID:  u.ID,
		Payload: speechPayload{
			Speaker: u.Speaker,
			T1:      u.T1,
			Text:    u.Text,
			Words:   u.Words,
		},
	}
}

// SortByTime keeps the original file order for simultaneous entries.
// Check source fields and ID positions in file order before calling it.
func SortByTime(entries []Entry) {
	// A timeline produced by Merge is already in order.
	for i := 1; i < len(entries); i++ {
		if entries[i].T < entries[i-1].T {
			slices.SortStableFunc(entries, func(a, b Entry) int { return cmp.Compare(a.T, b.T) })
			return
		}
	}
}

// CheckSrc refuses a timeline whose entries carry a src outside the
// documented "speech" | "event" set. Merge only ever writes those two, so
// this bites solely on a hand-edited or exchanged timeline.jsonl — where an
// unknown src previously vanished without a word: report bucketed entries by
// src with no default case, so the entry was absent from the rendered
// timeline while its time still counted toward the Duration header, and
// analyze still indexed its id as citable evidence. Silently omitting an
// entry from the human evidence artefact is the outcome the report package's
// own +Inf-sentinel fix rules out, so an unrenderable entry refuses loudly,
// naming its 1-based entry ordinal — the position among the file's records in
// order, which is the file's line number only when the file carries no blank
// lines (ReadJSONL skips those). The src value is routed through
// session.SafeText because it is attacker-authorable and the message reaches
// a terminal.
func CheckSrc(entries []Entry) error {
	for i, e := range entries {
		if err := e.checkSource(i + 1); err != nil {
			return err
		}
	}
	return nil
}

func (e Entry) checkSource(ordinal int) error {
	switch e.Src {
	case "speech", "event":
		return nil
	default:
		return fmt.Errorf("timeline entry %d: unknown src %q (want \"speech\" or \"event\")", ordinal, session.SafeText(e.Src))
	}
}

// ReadEntries reads timeline.jsonl at path, refusing an entry missing "t"
// before it reaches a caller that would otherwise read it as t=0 — merge
// never omits the field, so this bites solely on a hand-edited or exchanged
// timeline.jsonl. Without the check, a record missing "t" decoded leniently
// to 0, and both report and analyze placed it at the session's very start,
// sorted above everything that genuinely happened there: the same
// plant-words-at-the-opening hazard checkedUtterances already refuses on
// transcript.jsonl, reopened here because timeline.jsonl is exactly as
// exchangeable and this reader is the last boundary before the value is
// trusted. Positions named in the error are 1-based entry ordinals, which
// match file lines only when the file carries no blank lines (ReadJSONL
// skips those).
//
// t and a speech entry's payload t1 are also bounded to maxUtteranceSeconds,
// mirroring checkedUtterances' identical bound on transcript.jsonl. Merge
// never writes past that bound, so this too bites solely on a hand-edited or
// exchanged timeline.jsonl — but unlike the merge-time check, an extreme t1
// here reaches SpeechEnd unclamped for magnitude (only inversion is
// clamped), which report.Render's join window and analyze's session-range
// bound both trust directly: an oversized t1 pulls every later event into
// the entry it belongs to and widens analyze's accepted finding range to
// match.
func ReadEntries(path string) ([]Entry, error) {
	return ReadEntriesContext(context.Background(), path, nil)
}

// PayloadFilter lets a reader discard large fields before retaining an
// entry. It runs after time checks and cannot change the ID or source.
type PayloadFilter func(src string, payload map[string]any) map[string]any

// ReadEntriesContext checks cancellation between rows. A nil filter keeps
// every field for callers that need the full evidence.
func ReadEntriesContext(ctx context.Context, path string, filter PayloadFilter) ([]Entry, error) {
	var timeErr error
	out, err := session.MapPlainJSONLContext(ctx, path, func(raw *rawEntry, n int) Entry {
		r := *raw
		*raw = rawEntry{}
		if timeErr == nil {
			timeErr = r.checkTime(path, n)
		}
		if timeErr != nil {
			return Entry{}
		}
		if filter != nil {
			r.Payload = filter(r.Src, r.Payload)
		}
		return r.entry()
	})
	if err != nil {
		return nil, err
	}
	if timeErr != nil {
		return nil, timeErr
	}
	return out, nil
}

func (r rawEntry) entry() Entry {
	return Entry{T: *r.T, Src: r.Src, ID: r.ID, Payload: r.Payload}
}

func (r rawEntry) checkTime(path string, ordinal int) error {
	if r.T == nil {
		return fmt.Errorf("%s: entry %d is missing t; cannot place it on the session clock", path, ordinal)
	}
	if math.Abs(*r.T) > maxUtteranceSeconds {
		return fmt.Errorf("%s: entry %d has t %g; a session-relative time in seconds cannot exceed %g in magnitude", path, ordinal, *r.T, maxUtteranceSeconds)
	}
	if t1, ok := r.Payload["t1"].(float64); ok && math.Abs(t1) > maxUtteranceSeconds {
		return fmt.Errorf("%s: entry %d has t1 %g; a session-relative time in seconds cannot exceed %g in magnitude", path, ordinal, t1, maxUtteranceSeconds)
	}
	return nil
}

// ScanEntries validates a session timeline in file order without retaining
// its payloads. The payload is valid only during visit. As with ReadEntries
// followed by CheckSrc, decoding errors precede time errors, then sources.
func ScanEntries(dir string, visit func(Entry, int)) error {
	return ScanEntriesContext(context.Background(), dir, visit)
}

// ScanEntriesContext stops scanning if the caller abandons the report.
func ScanEntriesContext(ctx context.Context, dir string, visit func(Entry, int)) error {
	input, err := session.OpenRecordSource(filepath.Join(dir, session.TimelineFile))
	if err != nil {
		return session.TimelineReadError(dir, err)
	}
	defer input.Close()
	return ScanSource(ctx, input, visit)
}

// ScanSource applies ScanEntries to an already open timeline, so the
// caller can verify that same file at publication. The caller closes it.
func ScanSource(ctx context.Context, input *session.RecordSource, visit func(Entry, int)) error {
	path := input.Name()
	dir := filepath.Dir(path)
	var timeErr, sourceErr error
	err := session.ScanPlainJSONL(ctx, input, func(r *rawEntry, n int) {
		if timeErr == nil {
			timeErr = r.checkTime(path, n)
		}
		if timeErr == nil && sourceErr == nil {
			entry := r.entry()
			if sourceErr = entry.checkSource(n); sourceErr == nil {
				visit(entry, n)
			}
		}
		// A large map can be costly to clear on every subsequent short row.
		payload := r.Payload
		if len(payload) > 16 {
			payload = nil
		}
		clear(payload)
		*r = rawEntry{Payload: payload}
	})
	if err != nil {
		return session.TimelineReadError(dir, err)
	}
	if timeErr != nil {
		return session.TimelineReadError(dir, timeErr)
	}
	return sourceErr
}

// SpeechEnd returns the end time of a speech entry (its t1), falling back to
// its start time. A t1 that precedes t is clamped to t rather than returned
// as-is: checkedUtterances already clamps this exact hazard at merge time
// (an explicit t1 < t0 is dropped in favour of t0, with the reasoning in its
// comment), but a hand-edited or exchanged timeline.jsonl reaches SpeechEnd's
// callers — EventsNear, report's duration and clock join, analyze's session
// bound — without passing through checkedUtterances. Without the clamp here
// too, an inverted span silently inverts EventsNear's join window (hi < lo,
// matching no event), understates the report's Duration header below its own
// rendered body, and can reject an honestly-timed finding as outside the
// session bound analyze derives from it.
func SpeechEnd(e Entry) float64 {
	if t1, ok := e.Payload["t1"].(float64); ok && t1 >= e.T {
		return t1
	}
	return e.T
}

// ShiftedMicros adds two session times exactly when both have microsecond
// precision or coarser. This covers engine and event timestamps without
// rounding a finer-grained operator offset or a hand-edited time. At most
// twice the session limit per operand keeps the sum below 2^53 microseconds.
func ShiftedMicros(t, delta float64) (int64, bool) {
	if math.Abs(t) > 2*maxUtteranceSeconds || math.Abs(delta) > 2*maxUtteranceSeconds {
		return 0, false
	}
	a, b := math.Round(t*1e6), math.Round(delta*1e6)
	if a/1e6 != t || b/1e6 != delta {
		return 0, false
	}
	return int64(a + b), true
}

// WindowBounds gives the inclusive time range for report and evidence joins.
// Computing in whole microseconds where possible keeps 2.6 - 2.5 at 0.1
// without adding a tolerance that would also admit events outside the span.
func WindowBounds(start, end, window float64) (lo, hi float64) {
	shift := func(t, delta float64) float64 {
		if us, ok := ShiftedMicros(t, delta); ok {
			return float64(us) / 1e6
		}
		// Floating addition can cross a neighboring exact boundary by
		// one bit. Keep finer times on the correct side of that boundary
		// so an ordered join never skips an event a later row needs.
		sum := t + delta
		nearest := math.Round(t*1e6) / 1e6
		if us, ok := ShiftedMicros(nearest, delta); ok {
			bound := float64(us) / 1e6
			if t < nearest {
				return min(sum, bound)
			}
			return max(sum, bound)
		}
		return sum
	}
	return shift(start, -window), shift(end, window)
}

// EventsNear returns the IDs of event entries that fall inside the utterance
// span [u.T0-window, u.T1+window].
func EventsNear(entries []Entry, u Entry, window float64) []string {
	lo, hi := WindowBounds(u.T, SpeechEnd(u), window)
	var ids []string
	for _, e := range entries {
		if e.Src != "event" {
			continue
		}
		if e.T >= lo && e.T <= hi {
			ids = append(ids, e.ID)
		}
	}
	return ids
}

// maxUtteranceSeconds bounds the magnitude of an utterance's session-relative
// t0/t1. A real usability session is minutes to hours; 1e9 seconds (~31 years)
// is far past any genuine value while staying small enough that (t - t0) and the
// report's clock conversion never approach an integer or float hazard. It
// shares its limit with the human-readable session clock.
const maxUtteranceSeconds = session.MaxClockSeconds

// checkedInteractions enforces the two fields that
// docs/reference/session-directory.md marks required on an interaction — t and
// kind — and converts the accepted records for Merge. Without the check a
// record missing "t" decodes leniently to the zero value 0, which Merge
// turns into a relative time of (0 - t0)/1000: for a real anchor that is roughly
// minus fifty-six years. Merge would still count the event and the report would
// render it at the top of the timeline, so one malformed capture line would
// silently plant a phantom event at the very start of the evidence record — the
// least visible place for a fabrication to sit. A record with no kind is refused
// for the same reason: it would join the timeline naming no observed action.
// Refusing the whole merge names the offending line so the operator repairs the
// capture instead of reading a corrupted account of the session.
func checkedInteractions(path string, man session.Manifest) ([]Interaction, error) {
	// Only events require an epoch anchor. Preserve the original error
	// order: a JSON error anywhere in the file precedes a bad anchor or
	// a missing event field, even when converting the rows as we read.
	t0, anchorErr := man.T0()
	var fieldErr error
	out, err := session.MapPlainJSONL(path, func(raw *rawInteraction, n int) Interaction {
		r := *raw
		*raw = rawInteraction{}
		if fieldErr != nil || anchorErr != nil {
			return Interaction{}
		}
		ev, err := checkInteraction(r, t0)
		if err != nil {
			fieldErr = fmt.Errorf("%s: interaction %d %s", path, n, err)
		}
		return ev
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read interactions: %w", err)
	}
	if len(out) > 0 && anchorErr != nil {
		return nil, anchorErr
	}
	if fieldErr != nil {
		return nil, fieldErr
	}
	return out, nil
}

// checkInteraction enforces the required fields on one decoded interaction —
// the rules docs/reference/session-directory.md states — phrased so a caller
// can prefix the record's position ("interaction 3 …").
//
// t is epoch milliseconds, so a value at or below zero anchors the event at
// or before 1 January 1970 — no capture produces that, exactly the reasoning
// session.Manifest.T0 refuses a non-positive anchor on. Refusing it also
// forecloses the extreme: a t near math.MinInt64 makes (t - t0EpochMS) wrap on
// signed overflow in Merge and plant the event millions of years after
// session start, inflating the report's span while Merge still exits 0.
//
// The session-relative magnitude is bounded too — the epoch-ms twin of
// checkedUtterances' |t0| ≤ maxUtteranceSeconds check. The sign check
// rules out the negative extreme, but a huge positive t (up to MaxInt64) still
// yields rel = (t − t0)/1000 of ~9e15 s — no session time — which merge writes
// while exiting 0, then report counts toward the session span and session.Clock
// renders as the broken "--:--", and it also inflates analyze.indexTimeline's
// idx.end so a finding may be anchored anywhere up to it. checkedUtterances
// refuses the same absurd magnitude on the speech side; without this the
// interaction side was the asymmetric gap, admitting a session-relative time
// its own twin rejects. t0EpochMS is the manifest anchor the caller resolved.
//
// A record with no kind is refused because it would join the timeline naming
// no observed action.
func checkInteraction(r rawInteraction, t0EpochMS int64) (Interaction, error) {
	if r.T == nil {
		return Interaction{}, errors.New("is missing t; cannot place it on the session clock")
	}
	rec := Interaction{
		T:        *r.T,
		Kind:     r.Kind,
		Selector: r.Selector,
		Text:     r.Text,
		Value:    r.Value,
		Route:    r.Route,
	}
	if err := rec.Validate(t0EpochMS); err != nil {
		return Interaction{}, err
	}
	return rec, nil
}

// Validate checks a typed event against the same clock and kind rules
// used by the JSON reader. Only the reader can diagnose a missing field.
func (r Interaction) Validate(t0EpochMS int64) error {
	if r.T <= 0 {
		return fmt.Errorf("has t %d; an epoch-millisecond time must be positive", r.T)
	}
	if rel := float64(r.T-t0EpochMS) / 1000.0; math.Abs(rel) > maxUtteranceSeconds {
		return fmt.Errorf("has t %d, a session-relative time of %gs that exceeds %g in magnitude", r.T, rel, maxUtteranceSeconds)
	}
	if r.Kind == "" {
		return errors.New("is missing kind; an event must name what happened")
	}
	return nil
}

// DecodeInteraction checks one interactions.jsonl record against the
// same required fields and session clock as Merge. The error is phrased
// to follow the word "interaction".
func DecodeInteraction(line []byte, t0EpochMS int64) (Interaction, error) {
	var r rawInteraction
	if err := json.Unmarshal(line, &r); err != nil {
		return Interaction{}, errors.New("is not a JSON interaction object")
	}
	return checkInteraction(r, t0EpochMS)
}

// checkedUtterances enforces the one transcript field whose absence cannot be
// caught later — t0 — and converts the accepted records for Merge. It is
// the speech-side counterpart of checkedInteractions, and it exists because
// transcript.jsonl is as exchangeable and as hand-editable as interactions.jsonl
// while only the latter was ever guarded. Without the check a line missing "t0"
// decodes leniently to 0, Merge places it at the session's very start,
// and the report prints it at 00:00 above everything that genuinely happened
// there: a malformed transcript would silently plant words at the opening of the
// evidence record, with nothing to say the transcript never timed them. Refusing
// the whole merge names the offending line so the operator repairs the
// transcript instead of reading a fabricated account of when Alice spoke.
//
// A nil t1 is defaulted to t0 rather than refused. A missing end time cannot
// move an utterance to a moment it did not occur — the fabrication hazard t0
// carries — it can only shrink the span the report joins events against, and
// SpeechEnd already commits the package to a documented answer for a speech
// entry with no end: fall back to its start. Defaulting here reproduces that
// answer at the boundary instead of contradicting it, and it avoids the far
// worse alternative of a zero-valued t1 on an utterance at, say, t0 22, whose
// join window [t0-window, 0+window] is inverted and quietly matches no event at
// all. Discarding a whole session's recoverable testimony over a shrinkable
// window would be the disproportionate answer.
func checkedUtterances(path string) ([]Utterance, map[string]int, error) {
	// Refuse a duplicated utterance id at the boundary where the operator can
	// repair it. Merge copies each utterance's id verbatim, so a
	// transcript reusing one would flow into timeline.jsonl and be refused only
	// by analyze — naming a generated file the next merge would recreate,
	// instead of the transcript that carries the defect. Ids are compared in
	// their session.SafeText form, the form analyze indexes and the emitted
	// request shows, so two ids distinct only by stripped bytes count as the
	// collision they later become; empty ids are skipped (they cannot be cited,
	// and calling two id-less utterances duplicates of "" would misname the
	// problem).
	seen := make(map[string]int)
	var fieldErr error
	out, err := session.MapPlainJSONL(path, func(r *rawUtterance, n int) Utterance {
		var u Utterance
		if fieldErr == nil {
			u, fieldErr = checkUtterance(path, *r, n, seen)
		}
		// Repeated "words" keys can shorten a filled slice. Clear every
		// reusable slot so a later row cannot inherit even a hidden time.
		// Drop oversized buffers instead of clearing them for short rows.
		words := r.Words
		if cap(words) > 1024 || cap(words) > max(64, 4*len(words)) {
			words = nil
		}
		clear(words[:cap(words)])
		*r = rawUtterance{Words: words[:0]}
		return u
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("read transcript: %w", err)
	}
	if fieldErr != nil {
		return nil, nil, fieldErr
	}
	return out, seen, nil
}

func checkUtterance(path string, r rawUtterance, n int, seen map[string]int) (Utterance, error) {
	if r.T0 == nil {
		return Utterance{}, fmt.Errorf("%s: utterance %d is missing t0; cannot place it on the session clock", path, n)
	}
	if id := session.SafeText(r.ID); id != "" {
		if prev, dup := seen[id]; dup {
			return Utterance{}, fmt.Errorf("%s: utterance %d reuses id %q (first used by utterance %d; ids are compared with invisible characters stripped); ids must be unique for findings to cite them unambiguously", path, n, id, prev)
		}
		seen[id] = n
	}
	// A present t1 is accepted only when it does not precede t0. An explicit
	// t1 < t0 is the same inverted-window hazard the nil case is defaulted away
	// from: EventsNear would join over [t0-window, t1+window] with hi < lo and
	// silently match no event, detaching from the utterance the very
	// interactions spoken over it. Falling back to t0 reproduces the documented
	// SpeechEnd/nil-t1 answer rather than contradicting it — a missing or
	// backwards end can only shrink the join window, never move the utterance.
	// Bound the magnitude of t0 (and t1 below). Utterance times are
	// session-relative seconds where a small negative value is legitimate
	// (speech captured just before t0), so unlike the interaction side's
	// positive-epoch-ms rule this checks magnitude, not sign. An astronomically
	// large |t0| — a hand-edited transcript's 1e300 — is not a session time: it
	// overflows report's float64→int clock into a nonsensical duration and makes
	// the utterance's EventsNear join window span the whole session, so it
	// silently captures every event away from the utterances they were spoken
	// over. This is the speech-side twin of checkedInteractions' range refusal;
	// the report sink session.Clock defends the same class for hand-authored
	// timeline.jsonl that reaches it without passing through here.
	if math.Abs(*r.T0) > maxUtteranceSeconds {
		return Utterance{}, fmt.Errorf("%s: utterance %d has t0 %g; a session-relative time in seconds cannot exceed %g in magnitude", path, n, *r.T0, maxUtteranceSeconds)
	}
	t1 := *r.T0
	if r.T1 != nil && *r.T1 >= *r.T0 {
		if math.Abs(*r.T1) > maxUtteranceSeconds {
			return Utterance{}, fmt.Errorf("%s: utterance %d has t1 %g; a session-relative time in seconds cannot exceed %g in magnitude", path, n, *r.T1, maxUtteranceSeconds)
		}
		t1 = *r.T1
	}
	var words []Word
	for _, raw := range r.Words {
		if raw.T != nil {
			word := Word{W: raw.W, T: *raw.T}
			if word.Aligned() {
				if words == nil {
					words = make([]Word, 0, len(r.Words))
				}
				words = append(words, word)
			}
		}
	}
	return Utterance{
		ID:      r.ID,
		T0:      *r.T0,
		T1:      t1,
		Speaker: r.Speaker,
		Text:    r.Text,
		Words:   words,
	}, nil
}

// ErrOutput identifies an unusable timeline destination before merging
// evidence or running speech recognition.
var ErrOutput = errors.New("write timeline")

func CheckDestination(dir string) error {
	if _, err := session.CheckOutput(filepath.Join(dir, session.TimelineFile)); err != nil {
		return fmt.Errorf("%w: %w", ErrOutput, err)
	}
	return nil
}

// Merge reads manifest, transcript and interactions from dir, writes
// timeline.jsonl, and returns the number of speech and event entries.
func Merge(dir string) (speech, events int, err error) {
	return merge(dir, false)
}

// MergeNew builds the first timeline only, checking for a previous merge
// under the pipeline lock. A stale browser tab must not replace existing work.
func MergeNew(dir string) (speech, events int, err error) {
	return merge(dir, true)
}

func merge(dir string, newOnly bool) (speech, events int, err error) {
	man, err := session.LoadManifest(dir)
	if err != nil {
		return 0, 0, err
	}
	lock, err := session.LockPipeline(dir)
	if err != nil {
		return 0, 0, err
	}
	defer lock.Close()
	timelinePath := filepath.Join(dir, session.TimelineFile)
	if newOnly {
		if _, err := os.Lstat(timelinePath); !errors.Is(err, fs.ErrNotExist) {
			return 0, 0, fmt.Errorf("cannot create timeline: %s already exists or cannot be read", session.TimelineFile)
		}
	}
	if err := CheckDestination(dir); err != nil {
		return 0, 0, err
	}
	utts, ints, err := readInputs(dir, man)
	if err != nil {
		return 0, 0, err
	}
	count := len(utts) + len(ints)
	if count == 0 {
		// Writing zero entries would silently
		// destroy a timeline.jsonl a prior run already produced (transcript.jsonl
		// and interactions.jsonl both moved, renamed, or deleted since) and report
		// success. transcribe.Run and analyze.Ingest refuse a run that yields
		// nothing unconditionally, for the same reason; Merge only refuses it when
		// an existing timeline is there to protect, since an empty result is the
		// legitimate first outcome for a session with no transcript or
		// interactions yet.
		if fi, statErr := os.Stat(timelinePath); statErr == nil && fi.Size() > 0 {
			return 0, 0, fmt.Errorf("transcript and interactions together yield no entries; refusing to overwrite the existing %s (is one of %s / %s missing, or empty?)",
				session.TimelineFile, session.TranscriptFile, session.InteractionsFile)
		}
	}
	if err := session.WriteJSONLRows(timelinePath, count, mergeReader(man.T0EpochMS, utts, ints)); err != nil {
		return 0, 0, fmt.Errorf("write timeline: %w", err)
	}
	return len(utts), len(ints), nil
}

// CheckInputs returns the proposed counts only if the inputs are valid
// and the wrapped timeline fits. It never sorts or publishes the entries.
func CheckInputs(dir string, man session.Manifest) (speech, events int, err error) {
	utts, ints, err := readInputs(dir, man)
	if err != nil {
		return 0, 0, err
	}
	if err := checkSize(man.T0EpochMS, utts, ints); err != nil {
		return 0, 0, err
	}
	return len(utts), len(ints), nil
}

func readInputs(dir string, man session.Manifest) ([]Utterance, []Interaction, error) {
	uttsPath := filepath.Join(dir, session.TranscriptFile)
	utts, speechIDs, err := checkedUtterances(uttsPath)
	if err != nil {
		return nil, nil, err
	}
	intsPath := filepath.Join(dir, session.InteractionsFile)
	ints, err := checkedInteractions(intsPath, man)
	if err != nil {
		return nil, nil, err
	}

	if err := checkEventIDs(uttsPath, speechIDs, ints, nil); err != nil {
		return nil, nil, err
	}
	return utts, ints, nil
}

// Import assigns IDs to retained events followed by the new terminal
// output. Merge sees the same order in a single file.
func checkEventIDs(path string, speechIDs map[string]int, prior, added []Interaction) error {
	count := len(prior) + len(added)
	if count == 0 {
		return nil
	}
	// Test only exact generated IDs. Report the first collision by time,
	// breaking ties in file order as merge does.
	first := 0
	var firstTime int64
	for id := range speechIDs {
		suffix, ok := strings.CutPrefix(id, "ev-")
		if !ok {
			continue
		}
		n, err := strconv.Atoi(suffix)
		if err != nil || n <= 0 || n > count || id != eventID(n) {
			continue
		}
		var at int64
		if n <= len(prior) {
			at = prior[n-1].T
		} else {
			at = added[n-len(prior)-1].T
		}
		if first == 0 || at < firstTime || (at == firstTime && n < first) {
			first, firstTime = n, at
		}
	}
	if first != 0 {
		return fmt.Errorf("%s: utterance id %q collides with a synthesized event id; utterance ids must stay outside the ev-NNN namespace", path, eventID(first))
	}
	return nil
}
