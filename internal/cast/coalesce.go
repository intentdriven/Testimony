package cast

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
)

// The coalescing boundaries. A shell echoes a typed command back roughly one
// keystroke at a time, so one record per raw output event would fragment a
// single typed command across dozens of near-empty records. These are named
// constants rather than flags: an operator has no way to know what value to
// pass, and the values interact with report's -window, which is already a flag
// on the command that needs it.
const (
	// coalesceGapUS closes a record whose output never ends in a newline: a bare
	// prompt, a read prompt, a progress line. 250 ms sits above a human's typical
	// inter-keystroke interval (~100-200 ms), so a typed command still coalesces;
	// three orders of magnitude above the gaps inside a program's output burst,
	// so it never merges across a genuine pause; and an order of magnitude below
	// report's 2.5 s join window, so coalescing alone can never pull content
	// across a window boundary.
	coalesceGapUS = 250_000

	// maxCoalesceSpanUS caps how long one record may span, measured from its
	// first event. A record states one time — its first event's — so unbounded
	// coalescing would attribute minutes of output to a single early instant. One
	// second keeps the attribution error well inside report's 2.5 s default
	// window, so a record still joins to the utterance spoken over it.
	maxCoalesceSpanUS = 1_000_000
)

// castEntryIDMargin is demo's eventIDGrowthMargin twin, for the same reason:
// timeline.EventEntry stamps the placeholder id "ev-001", while the real
// ordinal depends on the record's position among every interaction in the
// session, so a measured entry is a lower bound and this margin covers the
// ordinal's growth. 32 spare bytes cover an "ev-%03d" ordinal up to 32 digits.
// (demo's constant is unexported, so the value is restated here with the
// citation rather than reached across the package boundary.)
const castEntryIDMargin = 32

// coalescer turns a stream of output events into interaction records: one
// record per line the terminal displayed, closed at the first of a newline, a
// coalesceGapUS inter-event gap, a maxCoalesceSpanUS span, or the JSONL line
// budget. It holds one pending record's text at a time.
//
// A record's t is always the time of the event that contributed its FIRST rune
// — never fabricated, never averaged — so a record cut by any of the four
// boundaries is honestly timed, and continuation records after a split carry
// the time of the event whose data they open with.
type coalescer struct {
	t0       int64 // manifest t0, epoch milliseconds
	offsetMS int64 // cast→session offset, milliseconds

	records    []timeline.Interaction
	entryBytes int // minimum merged bytes for these records alone
	dropped    int // records whose text renders empty
	measure    func(timeline.MergedEntry) (int, error)

	// A split line can start with blank fragments. Count them toward
	// the timeline only if this line eventually contains output.
	leading      []timeline.Interaction
	leadingBytes int
	continued    bool // an earlier piece of this line has content

	open    bool
	text    strings.Builder
	enc     int   // JSON-encoded length of the pending text
	budget  int   // encoded-text budget for the pending record
	firstUS int64 // cast-clock microseconds at the start of the record
	lastUS  int64 // cast-clock microseconds of the most recent event
}

// add appends one output event's runes to the pending record, closing and
// opening records at the boundaries above.
func (c *coalescer) add(ev castEvent) error {
	// Compare the original recording times. Rounding both ends to
	// milliseconds first can split events only 249.999 ms apart.
	if c.open && (ev.US-c.lastUS >= coalesceGapUS || ev.US-c.firstUS >= maxCoalesceSpanUS) {
		if err := c.close(false); err != nil {
			return err
		}
	}
	c.lastUS = ev.US
	for i, r := range ev.Data {
		if !c.open {
			if err := c.begin(ev.US); err != nil {
				return err
			}
			// Reserve only this line, and only when the worst-case JSON
			// expansion still fits. Oversize lines follow the split path.
			line, _, newline := strings.Cut(ev.Data[i:], "\n")
			size := len(line)
			if newline {
				size++
			}
			if size <= c.budget/6 {
				c.text.Grow(size)
			}
		}
		n := encodedRuneLen(r)
		// A rune is appended only if it keeps the running total within budget;
		// otherwise the record closes and the rune opens the next one, so a split
		// never falls inside a rune and concatenating a split's records reproduces
		// the event's decoded data exactly. The pending record must be non-empty
		// to split, so a rune that cannot fit even an empty record's budget is
		// still appended — and caught by close's measured check — rather than
		// looping for ever on a record it can never open.
		if c.enc > 0 && c.enc+n > c.budget {
			if err := c.close(true); err != nil {
				return err
			}
			if err := c.begin(ev.US); err != nil {
				return err
			}
		}
		c.text.WriteRune(r)
		c.enc += n
		// The newline is included in the record, and the next rune starts a new
		// one. This is the primary boundary and the one that makes the stream
		// legible: one record per line the terminal displayed. Carriage returns
		// are kept but are NOT a boundary — a progress bar emits many \r-separated
		// frames for one displayed line, and one record per frame would flood the
		// stream.
		if r == '\n' {
			if err := c.close(false); err != nil {
				return err
			}
		}
	}
	return nil
}

// flush closes the pending record at end of stream.
func (c *coalescer) flush() error {
	if !c.open {
		return nil
	}
	return c.close(false)
}

// begin opens a record at the cast-clock instant us and computes its encoded
// text budget.
//
// The budget is computed per record, from that record's own time, rather than
// once per run: the session-relative t a timeline entry carries varies in
// encoded length across a session (a 15-byte worst case against a 1-byte best
// one), and a record's time is known the moment it opens, so measuring it is
// exact where a single run-wide envelope would have to guess. The probe carries
// a one-rune text because timeline.Merge omits an empty text entirely,
// so an envelope measured without one under-counts by the whole `,"text":""`
// scaffolding.
func (c *coalescer) begin(us int64) error {
	// A single output event can contain many lines. Bound the retained
	// records even before the importer sees the end of this event.
	if err := c.checkSize(); err != nil {
		return err
	}
	// Only the recorded millisecond affects the size of the envelope.
	if c.budget == 0 || microsToMillis(c.firstUS) != microsToMillis(us) {
		probe := timeline.Interaction{T: c.recordTime(us), Kind: OutputKind, Text: "x"}
		n, err := c.entrySize(probe)
		if err != nil {
			return err
		}
		c.budget = session.MaxJSONLLine - (n - 1) - castEntryIDMargin
	}
	c.open = true
	c.firstUS = us
	c.enc = 0
	c.text.Reset()
	return nil
}

// close finishes a record. A size split is the only boundary where
// more bytes from this logical line follow in the next record.
func (c *coalescer) close(more bool) error {
	text := c.text.String()
	c.open = false
	c.enc = 0
	c.text.Reset()
	// Keep terminal control sequences in the evidence. A blank suffix
	// (even a lone newline) belongs to the preceding nonblank fragment.
	blank := !c.continued && session.TextRendersEmpty(text)
	if blank && !more {
		c.leading, c.leadingBytes = nil, 0
		c.dropped++
		return nil
	}
	rec := timeline.Interaction{T: c.recordTime(c.firstUS), Kind: OutputKind, Text: text}
	// The per-rune budget above is an assumption about another package's
	// encoder, so every finished record is additionally measured for real. The
	// check is unreachable if the table is right, and it is the difference
	// between a wrong table costing a refused run and a wrong table costing a
	// session no command can read back.
	n, err := c.entrySize(rec)
	if err != nil {
		return err
	}
	if n+castEntryIDMargin > session.MaxJSONLLine {
		return fmt.Errorf("record %d encodes to a %d-byte timeline entry, over the %d-byte JSONL line limit; this is an importer bug — please report it with the cast that triggered it",
			len(c.records)+1, n, session.MaxJSONLLine)
	}
	if blank {
		c.leadingBytes += n
		// An over-budget prefix can only be dropped with a blank line or
		// refused with a nonblank one. No need to retain its text.
		if c.entryBytes+c.leadingBytes <= session.MaxJSONLBytes {
			c.leading = append(c.leading, rec)
		} else {
			c.leading = nil
		}
		return nil
	}
	if c.leadingBytes > 0 {
		c.records = append(c.records, c.leading...)
		c.entryBytes += c.leadingBytes
		c.leading, c.leadingBytes = nil, 0
	}
	c.continued = more
	c.entryBytes += n
	c.records = append(c.records, rec)
	return nil
}

// The budget probe and final record share one encoder per import.
func (c *coalescer) entrySize(rec timeline.Interaction) (int, error) {
	if c.measure == nil {
		c.measure = session.NewJSONLSizer[timeline.MergedEntry]()
	}
	return c.measure(timeline.EventEntry(rec, c.t0))
}

// checkSize only counts the cast's own output. CheckImportSize accounts
// for the final event ordinals, existing interactions and transcript.
func (c *coalescer) checkSize() error {
	if c.entryBytes > session.MaxJSONLBytes {
		return fmt.Errorf("record %d: merged %s would exceed its %d-byte limit from terminal output alone; use a shorter recording", len(c.records), session.TimelineFile, session.MaxJSONLBytes)
	}
	return nil
}

// recordTime places a cast-clock instant on the session clock. An interaction's
// t is epoch milliseconds, so the arithmetic is integer throughout.
func (c *coalescer) recordTime(us int64) int64 {
	return c.t0 + c.offsetMS + microsToMillis(us)
}

// microsToMillis rounds a recording-clock instant from the microsecond grain
// scanCast carries to the millisecond an interaction records, half away from
// zero — math.Round's rule, in integers. This is the one place the rounding
// happens, which is what keeps a v2 and a v3 reading of the same recording on
// the same millisecond (see castTimeGrain). A recording clock never runs
// negative, since v2 refuses a decrease from zero and v3 a negative interval,
// but the negative case is handled rather than assumed.
func microsToMillis(us int64) int64 {
	if us < 0 {
		return -((-us + 500) / 1000)
	}
	return (us + 500) / 1000
}

// encodedRuneLen is the number of bytes r costs once encoding/json has written
// it into a JSON string with SetEscapeHTML(false) — the settings
// session.WriteJSONL and session.EncodedLen both use. Escaping, not raw length,
// is what consumes the line budget: an ESC byte costs six bytes encoded, and
// ANSI-coloured output is dense in them.
//
// The table is pinned against encoding/json by TestEncodedRuneLenMatchesJSON,
// so a stdlib change that invalidates it fails there rather than as a refused
// import.
func encodedRuneLen(r rune) int {
	switch {
	case r == '"' || r == '\\':
		return 2
	case r == '\n' || r == '\r' || r == '\t':
		return 2
	case r < 0x20:
		// Every other C0 control, ESC (0x1b) included, becomes a six-byte
		// u-escape. Backspace and form feed are the one place the table
		// deliberately over-counts: encoding/json has written those two as a
		// six-byte u-escape in some Go versions and as a two-byte short escape in
		// others, and an over-count costs a few unused bytes of a 4 MiB budget
		// while an under-count costs a false refusal.
		return 6
	case r == 0x2028 || r == 0x2029:
		// Escaped unconditionally, whatever SetEscapeHTML says.
		return 6
	}
	// Everything else is written literally, DEL and <, >, & included (the last
	// three only because HTML escaping is off).
	if n := utf8.RuneLen(r); n > 0 {
		return n
	}
	// A rune no encoder can write is replaced by U+FFFD. Unreachable from a
	// string encoding/json decoded, which is the only source here.
	return utf8.RuneLen(utf8.RuneError)
}
