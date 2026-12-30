package cast

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
)

// rewriteInteractions writes the replacement interactions.jsonl to dest
// (the session itself or its staging directory). It replaces the file whole: prior records from
// this importer are dropped, every other line is kept byte-for-byte in file
// order, and the new records are appended. It returns how many prior records
// were replaced.
//
// The rewrite cannot go through session.WriteJSONL: that encodes values, and
// would silently rewrite a foreign record's field order, number formatting, or
// an unknown field it cannot model. The checks WriteJSONL would have applied
// are therefore applied here instead, before anything is written — plus the
// merged-timeline total, which demo's capture endpoint can only estimate and an
// offline importer can measure.
//
// castName is the cast's display name for the size refusal.
func (c *coalescer) rewriteInteractions(dir, dest, castName string) (replaced int, err error) {
	path := filepath.Join(dir, session.InteractionsFile)
	prior, err := readInteractionLines(path)
	if err != nil {
		return 0, err
	}

	buf := c.interactionBuffer(prior.kept)
	enc := json.NewEncoder(buf)
	enc.SetEscapeHTML(false) // match session.WriteJSONL
	for i, rec := range c.records {
		if err := rec.Validate(c.t0); err != nil {
			return 0, fmt.Errorf("record %d %v", i+1, err)
		}
		start := buf.Len()
		if err := enc.Encode(rec); err != nil {
			return 0, fmt.Errorf("record %d: %w", i+1, err)
		}
		// Measure the actual bytes including Encode's newline.
		if size := buf.Len() - start; size > session.MaxJSONLLine {
			return 0, fmt.Errorf("record %d encodes to %d bytes, over the %d-byte JSONL line limit", i+1, size, session.MaxJSONLLine)
		}
	}
	if buf.Len() > session.MaxJSONLBytes {
		return 0, fmt.Errorf("importing %s would take %s past its %d-byte limit (%d bytes across %d lines); record shorter terminal sessions, or start a fresh session",
			castName, session.InteractionsFile, session.MaxJSONLBytes, buf.Len(), prior.lines+len(c.records))
	}
	if err := timeline.CheckImportSize(dir, c.t0, prior.sized, c.records); err != nil {
		return 0, err
	}

	if err := session.WriteFileAtomicNoFollow(filepath.Join(dest, session.InteractionsFile), buf.Bytes(), 0o644); err != nil {
		return 0, err
	}
	return prior.replaced, nil
}

func (c *coalescer) interactionBuffer(kept []byte) *bytes.Buffer {
	buf := bytes.NewBuffer(kept)
	if buf.Cap() == 0 {
		// A first import has no old file to reuse. The merged entries
		// already measured by close include the same escaped text plus
		// a larger envelope. checkSize bounds the reservation.
		buf.Grow(c.entryBytes)
	}
	return buf
}

// priorInteractions is what a rewrite keeps of the file it replaces.
type priorInteractions struct {
	kept     []byte                 // lines preserved verbatim, in file order
	lines    int                    // number of preserved lines
	replaced int                    // records from an earlier import, dropped
	sized    []timeline.Interaction // kept lines that decode, for the merged-timeline measurement
}

// readInteractionLines reads the existing interactions.jsonl and classifies its
// lines. A missing file is zero lines, not an error.
//
// A line whose kind equals OutputKind is a record from an earlier import and is
// dropped — that marker, and nothing else, is how a re-run identifies its own
// prior output. Every other line — a demo click, an input, a line this importer
// cannot decode at all, a blank line — is kept exactly as it was read, which is
// what makes a re-import byte-identical and leaves a -demo session's capture
// untouched.
func readInteractionLines(path string) (priorInteractions, error) {
	var prior priorInteractions
	b, err := session.ReadFileNoFollow(path, session.MaxJSONLBytes)
	if errors.Is(err, os.ErrNotExist) {
		return prior, nil
	}
	if errors.Is(err, session.ErrFileTooLarge) {
		return prior, fmt.Errorf("%s: exceeds %d bytes; refusing to read", path, session.MaxJSONLBytes)
	}
	if err != nil {
		return prior, err
	}
	// Compact the retained lines into the same storage. A kept line can
	// never overtake the unread tail, and the new records can reuse the
	// space occupied by the old import.
	prior.kept = b[:0]
	line := 0
	for len(b) > 0 {
		line++
		raw := b
		if i := bytes.IndexByte(b, '\n'); i >= 0 {
			raw, b = b[:i], b[i+1:]
		} else {
			b = nil
		}
		if len(raw)+1 > session.MaxJSONLLine {
			return priorInteractions{}, fmt.Errorf("%s:%d: line exceeds %d bytes; refusing to read", path, line, session.MaxJSONLLine)
		}
		// Skip large prior terminal payloads without decoding their text.
		// Other rows normally need just one decode, for the size check.
		probed := bytes.Contains(raw, []byte(OutputKind))
		if probed && priorOutput(raw) {
			prior.replaced++
			continue
		}
		// An interaction line that does not decode is not sized: merge will refuse
		// that session for its own, pre-existing reason, and import must not be
		// blamed for it.
		var rec timeline.Interaction
		if json.Unmarshal(raw, &rec) == nil {
			if rec.Kind == OutputKind { // escaped spelling
				prior.replaced++
				continue
			}
			prior.sized = append(prior.sized, rec)
		} else if !probed && priorOutput(raw) {
			// An unrelated field can be invalid even when kind is valid.
			prior.replaced++
			continue
		}
		// Decode before compacting because source and destination can overlap.
		prior.kept = append(prior.kept, raw...)
		// Terminate the final line even when its original newline is absent.
		prior.kept = append(prior.kept, '\n')
		prior.lines++
	}
	return prior, nil
}

func priorOutput(raw []byte) bool {
	var probe struct {
		Kind string `json:"kind"`
	}
	return json.Unmarshal(raw, &probe) == nil && probe.Kind == OutputKind
}
