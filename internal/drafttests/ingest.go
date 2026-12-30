package drafttests

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/intentdriven/Testimony/internal/analyze"
	"github.com/intentdriven/Testimony/internal/session"
)

// source is what a draft must restate about the finding it came from: the quote
// byte for byte and the severity unchanged, both held in the session.SafeText
// form the answering agent was shown.
type source struct {
	quote    string
	severity int
	id       string // the finding's raw id, for error messages
}

// Ingest validates the model's answer JSON from r against the draft schema and,
// only if every draft passes, writes tests.jsonl with status forced to
// "proposed". It is the sole validation boundary: a draft naming a finding that
// is not currently confirmed, claiming another session, carrying a quote that is
// not its finding's, restating a different severity, listing no step, or bearing
// a stray field is rejected here, transactionally (all errors reported, nothing
// written on any failure).
//
// It reads manifest.json and findings.jsonl only. Drafts are validated against
// the *findings*, never re-derived from the timeline: the finding is the record a
// human vouched for, and requiring equality against it is what makes this step
// structurally incapable of introducing new evidence.
//
// To protect the retained human record it refuses to overwrite a tests.jsonl
// that already holds decision records.
func Ingest(dir string, r io.Reader) ([]Draft, error) {
	man, err := session.LoadManifest(dir)
	if err != nil {
		return nil, err
	}
	input, findings, verdicts, err := analyze.OpenFindingsForIngest(dir)
	if err != nil {
		return nil, err
	}
	defer input.Close()
	confirmed, eff := analyze.ConfirmedFindings(findings, verdicts, nil)
	// Refused before a byte of the answer is read: with no eligible finding there
	// is nothing a draft could legally reference, so every draft in the answer
	// would fail the same rule and the operator would read a wall of errors
	// instead of the one fact that explains them.
	if len(confirmed) == 0 {
		return nil, noConfirmedFindings(dir, findings, eff)
	}
	sources := make(map[string]source, len(confirmed))
	for _, f := range confirmed {
		// Keyed and compared in SafeText form, the only form of the finding the
		// answering agent is ever shown (EmitRequest routes each marshalled finding
		// through SafeText). Indexing the raw bytes while the agent copies the
		// sanitised ones would make an honest, verbatim-copied answer impossible to
		// validate on a control-character-bearing session.
		sources[session.SafeText(f.ID)] = source{
			quote:    session.SafeText(f.Quote),
			severity: f.Severity,
			id:       f.ID,
		}
	}

	raws, rubric, err := session.ReadAnswer(r, "tests", "test drafts")
	if err != nil {
		return nil, err
	}
	if rubric != "" && !knownRubrics[rubric] {
		return nil, fmt.Errorf("unknown rubric %q (expected %s)", rubric, RubricVersion)
	}
	// An empty tests array (a bare `[]`, `{"tests":[]}`, or a truncated answer
	// file) is a no-op, not a truncating write: the commit below replaces the
	// file whole, so proceeding would erase a prior good tests.jsonl and report
	// success. Refuse it, mirroring the decision-overwrite guard.
	if len(raws) == 0 {
		return nil, fmt.Errorf("answer contains no test drafts; refusing to overwrite %s", session.TestsFile)
	}

	// Undecodable elements are dropped before validation, so the surviving slice
	// no longer aligns with the answer. Each survivor therefore carries the
	// position it held in the answer, and validate labels from that: otherwise a
	// failure in the third draft of an answer whose second one was undecodable
	// would be reported as "draft #2" — an index into a filtered slice the
	// operator never sees, pointing them at the wrong draft to fix.
	decoded := make([]positioned, 0, len(raws))
	var errs []error
	for i, raw := range raws {
		item, derr := decodeDraft(raw, i+1)
		if derr != nil {
			errs = append(errs, fmt.Errorf("draft #%d: %v", i+1, derr))
			continue
		}
		decoded = append(decoded, item)
	}
	errs = append(errs, validate(decoded, sources, man.Session)...)

	// The model is never trusted: every draft lands proposed, so a draft can never
	// be born accepted. Laundering the status here, before the size check below,
	// is what makes that check measure the line actually written rather than the
	// one the answer proposed.
	drafts := make([]Draft, len(decoded))
	for i, p := range decoded {
		drafts[i] = p.draft
		drafts[i].Status = "proposed"
	}
	records, sizeErrs := encodeDrafts(drafts, decoded)
	errs = append(errs, sizeErrs...)

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	if err := commitDrafts(dir, input, records); err != nil {
		return nil, err
	}
	return drafts, nil
}

// commitDrafts runs the decision guard and the whole-file replacement as one
// locked step, through session.CommitRecords — the same primitive
// analyze.commitFindings uses, so a concurrent `testimony review -kind tests`
// appending a decision cannot slip between the probe and the rewrite and have
// its record destroyed. The drafts were already held to both
// session.MaxJSONLLine and session.MaxJSONLBytes by encodeDrafts.
func commitDrafts(dir string, input *session.RecordSource, records [][]byte) error {
	path := filepath.Join(dir, session.TestsFile)
	return session.CommitRecords(session.Commit{
		Path:    path,
		Source:  input,
		Records: records,
		Guard: func(current io.Reader) error {
			held, err := session.HoldsRecordKind(current, path, "decision")
			if err != nil {
				return err
			}
			if held {
				return fmt.Errorf("refusing to overwrite %s: it already holds decision records (the retained human record)", session.TestsFile)
			}
			return nil
		},
	})
}

// encodeDrafts reports any draft whose tests.jsonl line — its JSON encoding
// plus the newline — would exceed session.MaxJSONLLine, the shared invariant
// every reader scans to, and also refuses an answer whose drafts would together
// exceed session.MaxJSONLBytes once written. Even with bounded draft and
// step counts, long individual steps can still produce a
// tests.jsonl that ParseRecords refuses to read back. Both checks run before any
// write and join the transactional error set, so an oversized answer leaves the
// previous tests.jsonl untouched rather than bricking it. Labels come from each
// draft's answer position for the same reason validate's do; a line already
// flagged as over-long is excluded from the total so one oversized draft cannot
// also trigger a redundant total-size error.
func encodeDrafts(drafts []Draft, decoded []positioned) ([][]byte, []error) {
	return session.EncodeRecords(session.TestsFile, drafts,
		func(i int) string { return draftLabel(drafts[i], decoded[i].at) },
		func(total int64, counted int) error {
			return fmt.Errorf("test drafts encode to %d bytes across %d drafts, exceeding the %d-byte %s file limit ParseRecords enforces; refusing to write a file review and render could not read back", total, counted, session.MaxJSONLBytes, session.TestsFile)
		},
	)
}

// rawDraft is how one element of the untrusted answer is decoded before it is
// trusted. Its Severity is a pointer so that an absent "severity" stays
// distinguishable from a present one (the rawFinding.T precedent): without it an
// answer omitting the field decodes to 0 and is reported as a *mismatch* against
// a value the answer never gave, sending the operator to correct a number
// instead of to supply one. Everything else mirrors Draft, which is the shape
// DisallowUnknownFields is closed against.
type rawDraft struct {
	ID             string                `json:"id"`
	Finding        string                `json:"finding"`
	Session        string                `json:"session"`
	Title          string                `json:"title"`
	Steps          session.AnswerStrings `json:"steps"`
	Expected       string                `json:"expected"`
	Observed       string                `json:"observed"`
	RationaleQuote string                `json:"rationale_quote"`
	Severity       *int                  `json:"severity"`
	Status         string                `json:"status"`
}

// decodeDraft strictly decodes one draft element. DisallowUnknownFields closes
// the shape: a hallucinated or mistyped field is a hard error rather than
// silently dropped. A missing "severity" is rejected here rather than in
// validate, because by the time a draft reaches validate its unset severity is
// indistinguishable from a stated 0 (see rawDraft).
func decodeDraft(raw json.RawMessage, at int) (positioned, error) {
	var rd rawDraft
	rd.Steps.Limit = maxSteps
	if err := session.DecodeAnswerRecord(raw, &rd); err != nil {
		return positioned{}, err
	}
	if rd.Severity == nil {
		return positioned{}, fmt.Errorf("missing severity; a draft must restate its finding's severity")
	}
	return positioned{at: at, excessSteps: rd.Steps.OverLimit, draft: Draft{
		ID:             rd.ID,
		Finding:        rd.Finding,
		Session:        rd.Session,
		Title:          rd.Title,
		Steps:          rd.Steps.Values,
		Expected:       rd.Expected,
		Observed:       rd.Observed,
		RationaleQuote: rd.RationaleQuote,
		Severity:       *rd.Severity,
		Status:         rd.Status,
	}}, nil
}

// positioned pairs a decoded draft with at: its 1-based position in the answer
// the operator actually wrote. The two differ whenever an earlier element failed
// to decode, because Ingest drops those before validation; the pairing is what
// lets an error say "draft #3" and mean the third draft in the answer, which is
// the only index the operator can count to.
type positioned struct {
	draft       Draft
	at          int
	excessSteps int
}

// draftLabel names a draft in an error message: its own id when that id is
// well-formed, and otherwise its position in the answer, which is the only
// handle the operator has on a draft whose id is unusable.
func draftLabel(d Draft, at int) string {
	if IsDraftID(d.ID) {
		return d.ID
	}
	return fmt.Sprintf("draft #%d", at)
}

// validate runs every schema rule against the decoded drafts and returns all
// errors (transactional and exhaustive), each naming the draft, the field, and
// the offending value. Positional labels come from each draft's recorded answer
// position, never from this loop's counter.
//
// Every value the answering agent saw in sanitised form is compared in
// session.SafeText form, and every presence test is decided on the rendered
// form: a value that is non-empty raw but strips to nothing renders as a blank
// in the review prompt and the test plan, so it must be refused here rather than
// admitted as content.
func validate(drafts []positioned, sources map[string]source, wantSession string) []error {
	var errs []error
	seen := map[string]int{}
	expectedSession := session.SafeText(wantSession)

	for _, p := range drafts {
		d := p.draft
		label := draftLabel(d, p.at)
		if !IsDraftID(d.ID) {
			errs = append(errs, fmt.Errorf("%s: id %q must match ^T-\\d{3}$", label, d.ID))
		} else if prev, dup := seen[d.ID]; dup {
			errs = append(errs, fmt.Errorf("%s: duplicate id (first seen at draft #%d)", d.ID, prev))
		} else {
			seen[d.ID] = p.at
		}

		// finding: must name a currently-confirmed, non-Mode-B finding. Enforced
		// here as well as in the request (emit omits every non-eligible finding),
		// so a hand-written or stale answer cannot smuggle a draft of an
		// unverified, rejected, or duplicate finding past this boundary.
		src, ok := sources[session.SafeText(d.Finding)]
		if !ok {
			errs = append(errs, fmt.Errorf("%s: finding %q is not a confirmed finding in %s", label, d.Finding, session.FindingsFile))
		}

		if session.SafeText(d.Session) != expectedSession {
			errs = append(errs, fmt.Errorf("%s: session %.120q is not this session (%.120q in %s)", label, d.Session, wantSession, session.ManifestFile))
		}

		title := strings.TrimSpace(session.SafeText(d.Title))
		if title == "" {
			errs = append(errs, fmt.Errorf("%s: title must be non-empty", label))
		} else if n := utf8.RuneCountInString(title); n > maxTitle {
			errs = append(errs, fmt.Errorf("%s: title is %d characters, exceeding the limit of %d", label, n, maxTitle))
		}

		if p.excessSteps != 0 {
			errs = append(errs, fmt.Errorf("%s: steps lists %d entries, exceeding the limit of %d", label, p.excessSteps, maxSteps))
		} else if len(d.Steps) == 0 {
			errs = append(errs, fmt.Errorf("%s: steps must be non-empty", label))
		}
		for i, s := range d.Steps {
			if strings.TrimSpace(session.SafeText(s)) == "" {
				errs = append(errs, fmt.Errorf("%s: step %d must be non-empty", label, i+1))
			}
		}

		if strings.TrimSpace(session.SafeText(d.Expected)) == "" {
			errs = append(errs, fmt.Errorf("%s: expected must be non-empty", label))
		}
		if strings.TrimSpace(session.SafeText(d.Observed)) == "" {
			errs = append(errs, fmt.Errorf("%s: observed must be non-empty", label))
		}

		// rationale_quote and severity must be the source finding's own, not a
		// re-derivation: equality is what makes this step structurally incapable of
		// introducing evidence the human never vouched for, and a mismatch is the
		// cheapest available signal that the draft was linked to the wrong finding.
		// Both are skipped when the finding itself is unknown — there is nothing to
		// compare against, and a second error would only restate the first.
		if ok {
			if session.SafeText(d.RationaleQuote) != src.quote {
				errs = append(errs, fmt.Errorf("%s: rationale_quote %q is not finding %s's quote; it must be copied byte for byte", label, d.RationaleQuote, session.SafeText(src.id)))
			}
			if d.Severity != src.severity {
				errs = append(errs, fmt.Errorf("%s: severity %d does not match finding %s's severity %d", label, d.Severity, session.SafeText(src.id), src.severity))
			}
		}
	}
	return errs
}
