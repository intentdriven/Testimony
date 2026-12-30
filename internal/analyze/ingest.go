package analyze

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
)

// LoadTimeline reads the merged timeline, hinting to run merge first when it is
// missing (matching report), and orders it by time the same way report does: a
// hand-edited or exchanged timeline.jsonl reaches this reader directly, and an
// out-of-order one was presented to EmitRequest's "read the timeline in order"
// prompt in file order rather than chronological order, letting a hand-edited
// file mislead the analysis it asks for. Checked before the sort, matching
// report, so the duplicate-id positions below still reflect the file's record
// order. It refuses a timeline this package cannot validate findings against:
// an unknown src (timeline.CheckSrc) or a duplicate entry id.
// The duplicate check exists because analyze is the one id-keyed consumer left:
// of two utterances sharing an id only the later would survive in the
// index — an honest verbatim quote of the first is rejected,
// while a quote of the second validates for a finding anchored at the first's
// time, durably pairing a quote with a moment it was never spoken at. Merge
// refuses a duplicated utterance id at the transcript boundary and an
// utterance id colliding with the event ids it synthesises (see
// timeline.checkedUtterances and the id scan in timeline.Merge), so this
// check bites on a hand-edited or exchanged timeline.jsonl, which reaches this
// reader without passing through merge — report deliberately stays positional
// and keeps rendering such a file. Ids are compared in their session.SafeText
// form, the form the index and the emitted request use, so two ids distinct
// only by stripped bytes count as duplicates too. Entries with an empty id are
// skipped: they cannot be cited, and calling two id-less lines "duplicates of
// \"\"" would misname the actual problem. Positions are 1-based entry
// ordinals, which match file lines only when the file has no blank lines
// (ReadJSONL skips those).
//
// It is exported because internal/drafttests reads the same timeline under the
// same refusals: the event window a regression-test draft is reconstructed from
// must not be built over a file whose entry ids are ambiguous or whose src this
// package cannot place.
func LoadTimeline(dir string) ([]timeline.Entry, error) {
	return LoadTimelineContext(context.Background(), dir, nil)
}

// LoadTimelineContext lets a browser cancel a read or keep only display fields.
func LoadTimelineContext(ctx context.Context, dir string, filter timeline.PayloadFilter) ([]timeline.Entry, error) {
	entries, err := timeline.ReadEntriesContext(ctx, filepath.Join(dir, session.TimelineFile), filter)
	if err != nil {
		return nil, session.TimelineReadError(dir, err)
	}
	if err := timeline.CheckSrc(entries); err != nil {
		return nil, err
	}
	seen := make(entryPositions, len(entries))
	for i, e := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := seen.add(e.ID, i+1); err != nil {
			return nil, err
		}
	}
	timeline.SortByTime(entries)
	return entries, nil
}

type entryPositions map[string]int

func (seen entryPositions) add(id string, ordinal int) error {
	id = session.SafeText(id)
	if id == "" {
		return nil
	}
	if prev, dup := seen[id]; dup {
		return fmt.Errorf("timeline id %q appears at entries %d and %d: ids must be unique for evidence to cite them unambiguously", id, prev, ordinal)
	}
	seen[id] = ordinal
	return nil
}

// TimelineStatus checks whether the timeline is usable and whether newer
// evidence differs. Keep the file-order diagnostics of LoadTimeline without
// sorting data that the session summary will immediately discard.
func TimelineStatus(dir string, man session.Manifest) (ready, changed bool, err error) {
	seen := make(entryPositions)
	var idErr error
	changed, err = timeline.ScanForStatus(dir, man, func(e timeline.Entry, n int) {
		ready = true
		if idErr == nil {
			idErr = seen.add(e.ID, n)
		}
	})
	if err != nil {
		return false, false, err
	}
	if idErr != nil {
		return false, false, idErr
	}
	return ready, changed, nil
}

// Ingest validates the model's answer JSON from r against the findings schema
// and, only if every finding passes, writes findings.jsonl with status forced
// to "unverified". It is the sole validation boundary: unknown evidence,
// fabricated quotes, bad enums, out-of-range severity, phantom selectors, and
// stray fields are all rejected here, transactionally (all errors reported,
// nothing written on any failure). To protect the retained precision record it
// refuses to overwrite a findings.jsonl that already holds verdict records.
//
// prov is the operator's declaration of what answered the request (see
// NewProvenance, which is the only way to build a valid one). It is written as
// the first line of the same file, in the same commit, so a re-ingest replaces
// the provenance record together with the findings it accompanies: a provenance
// line can never outlive the findings it describes, and findings can never
// acquire a provenance from a different run.
func Ingest(dir string, r io.Reader, prov Provenance) ([]Finding, error) {
	return ingest(dir, r, prov, false)
}

// IngestNew applies the same validation as Ingest and refuses to replace
// any existing findings, including candidates that have no verdicts yet.
func IngestNew(dir string, r io.Reader, prov Provenance) ([]Finding, error) {
	return ingest(dir, r, prov, true)
}

func ingest(dir string, r io.Reader, prov Provenance, newOnly bool) ([]Finding, error) {
	// Checked before anything is read, let alone written: this file's first line
	// is the caller's to supply, and an unwritable one is a fact about the
	// argument alone — the same reason AppendRecord pre-flights its record before
	// the open. Without it a zero-valued Provenance commits a line ParseRecords
	// refuses, so the very next Load of a file Ingest reported writing fails.
	if err := prov.Valid(); err != nil {
		return nil, err
	}
	input, err := session.OpenRecordSource(filepath.Join(dir, session.TimelineFile))
	if err != nil {
		return nil, session.TimelineReadError(dir, err)
	}
	defer input.Close()
	idx, err := indexTimeline(input)
	if err != nil {
		return nil, err
	}

	raws, rubric, err := session.ReadAnswer(r, "findings", "findings")
	if err != nil {
		return nil, err
	}
	if rubric != "" && !knownRubrics[rubric] {
		return nil, fmt.Errorf("unknown rubric %q (expected %s)", rubric, RubricVersion)
	}
	// An empty answer must never replace a prior set of findings.
	if len(raws) == 0 {
		return nil, fmt.Errorf("answer contains no findings; refusing to overwrite %s", session.FindingsFile)
	}

	// Undecodable elements are dropped before validation, so the surviving slice
	// no longer aligns with the answer. Each survivor therefore carries the
	// position it held in the answer, and validate labels from that: otherwise a
	// failure in the third finding of an answer whose second one was undecodable
	// would be reported as "finding #2" — an index into a filtered slice the
	// operator never sees, pointing them at the wrong finding to fix.
	decoded := make([]positioned, 0, len(raws))
	var errs []error
	for i, raw := range raws {
		item, derr := decodeFinding(raw, i+1)
		if derr != nil {
			errs = append(errs, fmt.Errorf("finding #%d: %v", i+1, derr))
			continue
		}
		decoded = append(decoded, item)
	}
	errs = append(errs, validate(decoded, idx)...)

	// The model is never trusted: every finding lands unverified. Laundering the
	// status here, before the size check below, is what makes that check measure
	// the line actually written rather than the one the answer proposed.
	findings := make([]Finding, len(decoded))
	for i, p := range decoded {
		findings[i] = p.finding
		findings[i].Status = "unverified"
	}
	provLine, err := json.Marshal(prov)
	if err != nil {
		return nil, fmt.Errorf("write %s: %w", session.FindingsFile, err)
	}
	records, sizeErrs := encodeFindings(findings, decoded, provLine)
	errs = append(errs, sizeErrs...)

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	if err := commitFindings(dir, input, records, newOnly); err != nil {
		return nil, err
	}
	return findings, nil
}

// commitFindings checks for verdicts and replaces the findings under one
// lock, so a concurrent review cannot lose a decision between the two.
// The findings were already held to both
// session.MaxJSONLLine and session.MaxJSONLBytes by encodeFindings, which is
// the pre-flight CommitRecords leaves to its callers because only they can name a
// record by its own id or its position in an answer.
//
// The commit uses the exact bytes that passed the size check.
func commitFindings(dir string, input *session.RecordSource, records [][]byte, newOnly bool) error {
	path := filepath.Join(dir, session.FindingsFile)
	return session.CommitRecords(session.Commit{
		Path:    path,
		Source:  input,
		Records: records,
		Guard: func(current io.Reader) error {
			if newOnly {
				if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
					return os.ErrExist
				}
				return nil
			}
			held, err := session.HoldsRecordKind(current, path, "verdict")
			if err != nil {
				return err
			}
			if held {
				return fmt.Errorf("refusing to overwrite %s: it already holds verdict records (the retained precision record)", session.FindingsFile)
			}
			return nil
		},
	})
}

// encodeFindings reports any finding whose findings.jsonl line — its JSON
// encoding plus the newline WriteJSONL appends — would exceed
// session.MaxJSONLLine, the shared invariant every reader scans to, and also
// refuses an answer whose findings would together exceed session.MaxJSONLBytes
// once written. A bounded number of findings can still exceed the byte
// limit because each finding can repeat a long quote. Both checks matter
// when reopening the file in report or review. The limits are not
// equivalent for the re-ingest guard. It checks the line limit while
// streaming the whole file, so a prior answer over the total limit can
// still be replaced if it contains no human decisions. Both
// checks here run before any write and join the transactional error set, so
// an oversized answer leaves the previous findings.jsonl untouched rather
// than bricking it — the write-side pre-flight WriteJSONL's two callers get,
// which findings.jsonl otherwise lacks because it is committed through
// session.CommitRecords rather than WriteJSONL. Labels come from
// each finding's answer position for the same reason validate's do; a line
// already flagged as over-long is excluded from the total so one oversized
// finding cannot also trigger a redundant total-size error.
func encodeFindings(findings []Finding, decoded []positioned, provLine []byte) ([][]byte, []error) {
	return session.EncodeRecords(session.FindingsFile, findings,
		func(i int) string { return findingLabel(findings[i], decoded[i].at) },
		func(total int64, counted int) error {
			return fmt.Errorf("%d findings and the provenance record encode to %d bytes, exceeding the %d-byte %s file limit ParseRecords enforces; refusing to write a file report and review could not read back", counted, total, session.MaxJSONLBytes, session.FindingsFile)
		}, provLine,
	)
}

// rawFinding is how one element of the untrusted answer is decoded before it is
// trusted. Its T is a pointer so that an absent "t" stays distinguishable from a
// genuine 0: a finding anchored at the very start of the session legitimately
// carries t equal to 0, so a value-typed field cannot tell the two apart. With
// one, an answer omitting "t" decodes to 0 and sails through validate's range
// check — whose floor is 0 for any normal session — and the finding is filed at
// [00:00] by report and review, tens of seconds from the utterance it quotes,
// with nothing on the record to say the model never placed it. Every other
// required field's absence is already caught by its own rule, so t is the lone
// one needing this. Everything else mirrors Finding, which is the shape
// DisallowUnknownFields is closed against.
type rawFinding struct {
	ID       string                `json:"id"`
	T        *float64              `json:"t"`
	Type     string                `json:"type"`
	Severity int                   `json:"severity"`
	Mode     string                `json:"mode,omitempty"`
	Quote    string                `json:"quote"`
	Evidence session.AnswerStrings `json:"evidence"`
	UI       *UI                   `json:"ui,omitempty"`
	Status   string                `json:"status"`
}

// decodeFinding strictly decodes one finding element. DisallowUnknownFields
// closes the shape: a hallucinated or mistyped field is a hard error rather
// than silently dropped, and it applies to the nested ui object too. A missing
// "t" is rejected here rather than in validate, because by the time a finding
// reaches validate its unset t is indistinguishable from an honest 0 (see
// rawFinding).
func decodeFinding(raw json.RawMessage, at int) (positioned, error) {
	var rf rawFinding
	rf.Evidence.Limit = maxEvidence
	if err := session.DecodeAnswerRecord(raw, &rf); err != nil {
		return positioned{}, err
	}
	if rf.T == nil {
		return positioned{}, fmt.Errorf("missing t; a finding must name the moment it is anchored to")
	}
	return positioned{at: at, excessEvidence: rf.Evidence.OverLimit, finding: Finding{
		ID:       rf.ID,
		T:        *rf.T,
		Type:     rf.Type,
		Severity: rf.Severity,
		Mode:     rf.Mode,
		Quote:    rf.Quote,
		Evidence: rf.Evidence.Values,
		UI:       rf.UI,
		Status:   rf.Status,
	}}, nil
}
