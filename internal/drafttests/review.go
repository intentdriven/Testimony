package drafttests

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/intentdriven/Testimony/internal/analyze"
	"github.com/intentdriven/Testimony/internal/session"
)

// ReviewOptions configures a `review -kind tests` run. It mirrors review.Options
// field for field where the two agree; the vocabulary differs because a
// decision's "edited" carries a payload no verdict ever does.
type ReviewOptions struct {
	Dir      string    // session directory
	Test     string    // non-interactive: the draft to decide (T-NNN)
	Decision string    // non-interactive: accepted | edited | rejected
	EditIn   io.Reader // with Decision "edited": the replacement fields as a JSON object
	In       io.Reader // interactive input
	Out      io.Writer // status and prompts
	IsTTY    bool      // whether In is an interactive terminal
	Guided   bool      // explain choices and preview decisions in the interactive walk
	Today    string    // ISO date stamped onto decisions (YYYY-MM-DD)
}

// Review records human decisions on the session's test drafts. With
// -test/-decision it records one decision non-interactively; otherwise it walks
// the proposed drafts interactively (skipping cleanly when stdin is not a
// terminal, so CI never blocks).
func Review(opts ReviewOptions) error {
	// Load reads dir/tests.jsonl, so a session directory that does not exist at
	// all satisfies fs.ErrNotExist exactly like one that exists but has simply
	// never been through `draft-tests -ingest`. Checking the directory itself
	// first names the actual problem and reserves the ingest hint for the case it
	// actually describes — the same order review.Run uses for findings.
	if fi, err := os.Stat(opts.Dir); err != nil || !fi.IsDir() {
		if err == nil {
			err = fmt.Errorf("%s is not a directory", opts.Dir)
		}
		return fmt.Errorf("session directory: %w", err)
	}
	drafts, decisions, err := loadDrafts(opts.Dir, session.Manifest{})
	if err != nil {
		return err
	}

	if opts.Test != "" || opts.Decision != "" {
		return singleDecision(opts, drafts)
	}

	if !opts.IsTTY {
		_, err := fmt.Fprintln(opts.Out, "review: stdin is not a terminal; skipping the interactive walk "+
			"(use -test T-NNN -decision accepted|edited|rejected for a single decision).")
		return err
	}
	return walk(opts, drafts, decisions)
}

// findingsFor reads the session's findings so the walk and the render can name
// each draft's source type and clock. They are decoration, not substance — the
// draft carries the steps, the expectation, and the quote — so an unreadable or
// absent findings.jsonl degrades to placeholders rather than blocking a human
// decision that is already overdue.
func findingsFor(dir string) map[string]*analyze.Finding {
	_, findings, _, err := analyze.Load(dir)
	if err != nil {
		return nil
	}
	return analyze.FindingsByID(findings)
}

// singleDecision records one decision non-interactively.
func singleDecision(opts ReviewOptions, drafts []Draft) error {
	if opts.Test == "" {
		return fmt.Errorf("-test is required with -decision")
	}
	if opts.Decision == "" {
		return fmt.Errorf("-decision is required with -test")
	}
	decision, err := ParseDecisionFlag(opts.Decision)
	if err != nil {
		return err
	}
	// The CLI refuses this at the usage status; checked here too so the refusal is
	// a property of the API rather than of one caller's invariants — an edit
	// carried alongside "accepted" or "rejected" would otherwise be silently
	// discarded.
	if decision != "edited" && opts.EditIn != nil {
		return fmt.Errorf("-edit applies only to -decision edited")
	}
	target := draftByID(drafts, opts.Test)
	if target == nil {
		return fmt.Errorf("test draft %s not found", session.SafeText(opts.Test))
	}
	var edit *Edit
	if decision == "edited" {
		// Every interactive path in this repo has a non-interactive twin; making
		// "edited" the one exception would put the only lossy decision out of reach
		// of a script or an agent host.
		if opts.EditIn == nil {
			return fmt.Errorf("-edit is required with -decision edited")
		}
		edit, err = ParseEdit(opts.EditIn)
		if err != nil {
			return err
		}
	}
	// The decision's Test must carry the draft's actual (raw) id, not the
	// operator's clean flag value: EffectiveStatus keys on the raw id, so a
	// decision recorded under the rendered form would silently fail to attach to a
	// draft whose raw id draftByID only matched via SafeText.
	rec := Decision{Kind: "decision", Test: target.ID, Decision: decision, At: opts.Today, Edit: edit}
	if err := AppendDecision(opts.Dir, rec, target); err != nil {
		return err
	}
	return session.ConfirmReview(opts.Out, describe(rec))
}

// ParseEdit decodes a replacement-fields object — the `-edit FILE` payload — with
// unknown fields disallowed, so an edit naming `finding`, `session`, `severity`,
// `rationale_quote`, or `id` is a hard error rather than a silently dropped key.
// An edit cannot link a draft to a different finding or session. Any decision
// blocks further ingest into that file. Each field follows the draft's own
// rules, and an edit with no fields is refused.
func ParseEdit(r io.Reader) (*Edit, error) {
	data, err := io.ReadAll(io.LimitReader(r, session.MaxAnswerBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > session.MaxAnswerBytes {
		return nil, fmt.Errorf("edit exceeds %d bytes: refusing to read", session.MaxAnswerBytes)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	start, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("parse edit: %w", err)
	}
	if start != json.Delim('{') {
		return nil, fmt.Errorf("parse edit: expected a JSON object")
	}
	var e Edit
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("parse edit: %w", err)
		}
		// Match encoding/json's case-insensitive field lookup.
		name, ok := key.(string)
		if !ok {
			return nil, fmt.Errorf("parse edit: expected a field name")
		}
		switch strings.ToLower(name) {
		case "title":
			err = readEditField(dec, &e.Title)
		case "steps":
			if e.Steps != nil {
				err = errors.New("duplicate field")
				break
			}
			steps := session.AnswerStrings{Limit: maxSteps}
			if err = dec.Decode(&steps); err != nil {
				break
			}
			if steps.OverLimit != 0 {
				return nil, tooManySteps(steps.OverLimit)
			}
			if steps.Values == nil {
				err = errors.New("cannot be null")
				break
			}
			e.Steps = &steps.Values
		case "expected":
			err = readEditField(dec, &e.Expected)
		case "observed":
			err = readEditField(dec, &e.Observed)
		default:
			return nil, fmt.Errorf("parse edit: unknown field %q", name)
		}
		if err != nil {
			return nil, fmt.Errorf("parse edit: %s: %w", name, err)
		}
	}
	if _, err := dec.Token(); err != nil { // closing brace
		return nil, fmt.Errorf("parse edit: %w", err)
	}
	if len(bytes.Trim(data[dec.InputOffset():], " \t\r\n")) != 0 {
		return nil, fmt.Errorf("parse edit: expected a single JSON object, found trailing data")
	}
	if err := checkEdit(&e); err != nil {
		return nil, err
	}
	return &e, nil
}

// Decoding directly into Edit would silently discard both explicit nulls
// and earlier values of repeated fields. Every supplied field must survive.
func readEditField[T any](dec *json.Decoder, field **T) error {
	if *field != nil {
		return errors.New("duplicate field")
	}
	if err := dec.Decode(field); err != nil {
		return err
	}
	if *field == nil {
		return errors.New("cannot be null")
	}
	return nil
}

func tooManySteps(count int) error {
	return fmt.Errorf("edit: steps lists %d entries, exceeding the limit of %d", count, maxSteps)
}

// checkEdit holds each present member of an edit to the draft rule for that
// field, so a replacement can never be weaker than what it replaces.
func checkEdit(e *Edit) error {
	if e.empty() {
		return fmt.Errorf("edit names no field; give at least one of title, steps, expected, observed")
	}
	if e.Title != nil {
		t := strings.TrimSpace(session.SafeText(*e.Title))
		if t == "" {
			return fmt.Errorf("edit: title must be non-empty")
		}
		if n := len([]rune(t)); n > maxTitle {
			return fmt.Errorf("edit: title is %d characters, exceeding the limit of %d", n, maxTitle)
		}
	}
	if e.Steps != nil {
		steps := *e.Steps
		if len(steps) == 0 {
			return fmt.Errorf("edit: steps must be non-empty")
		}
		if len(steps) > maxSteps {
			return tooManySteps(len(steps))
		}
		for i, s := range steps {
			if strings.TrimSpace(session.SafeText(s)) == "" {
				return fmt.Errorf("edit: step %d must be non-empty", i+1)
			}
		}
	}
	if e.Expected != nil && strings.TrimSpace(session.SafeText(*e.Expected)) == "" {
		return fmt.Errorf("edit: expected must be non-empty")
	}
	if e.Observed != nil && strings.TrimSpace(session.SafeText(*e.Observed)) == "" {
		return fmt.Errorf("edit: observed must be non-empty")
	}
	return nil
}

// errPersist marks an error that arose while writing a decision to disk, as
// distinct from the validation errors the walk raises for an unrecognised
// keystroke or a rejected edit. The walk must be able to tell them apart: a
// validation error is a genuine retry situation and is printed as a hint,
// whereas a failed append means the human's decision never reached tests.jsonl.
// Conflating the two would let the walk print a retry hint and exit 0 while
// silently losing the decision, so anything wrapping this sentinel aborts the
// walk and propagates to the CLI's non-zero exit.
var errPersist = errors.New("recording the decision failed")

// walk interactively decides each proposed draft in id order.
func walk(opts ReviewOptions, drafts []Draft, decisions []Decision) error {
	eff := EffectiveStatus(drafts, decisions)
	var queue []Draft
	for _, d := range drafts {
		if eff[d.ID].Value == "proposed" {
			queue = append(queue, d)
		}
	}
	sort.Slice(queue, func(i, j int) bool { return queue[i].ID < queue[j].ID })
	prompt := session.NewPrompt(opts.In, opts.Out)
	prompt.Guided = opts.Guided
	opts.Out = prompt
	if len(queue) == 0 {
		fmt.Fprintln(opts.Out, "No proposed test drafts to review.")
		return prompt.Err()
	}
	findings := findingsFor(opts.Dir)

	for i, d := range queue {
		fmt.Fprintf(opts.Out, "\n(%d/%d) ", i+1, len(queue))
		finding := findings[session.SafeText(d.Finding)]
		printDraft(opts.Out, d, finding)
		for {
			choice, ok := prompt.Choice("[a]ccept [e]dit [r]eject [s]kip [q]uit: ", "Is this a useful regression test?",
				session.Action{Label: "Accept", Meaning: "Keep this draft"},
				session.Action{Label: "Edit", Meaning: "Revise the draft"},
				session.Action{Label: "Reject", Meaning: "Set aside"})
			if !ok {
				return prompt.Err()
			}
			done, quit, verr := applyChoice(opts, d, finding, choice, prompt)
			if verr != nil {
				// Only an invalid choice or an invalid edit is worth re-prompting
				// for; a persistence failure is not something the operator can
				// retype their way out of, and swallowing it here would end the run
				// successfully with the decision lost.
				if errors.Is(verr, errPersist) || prompt.Err() != nil {
					return verr
				}
				fmt.Fprintf(opts.Out, "  %v\n", verr)
				continue
			}
			if quit {
				return prompt.Err()
			}
			if done {
				break
			}
		}
	}
	return prompt.Err()
}

// applyChoice handles one keystroke. done means advance to the next draft; quit
// means stop the walk.
func applyChoice(opts ReviewOptions, d Draft, finding *analyze.Finding, choice string, prompt *session.Prompt) (done, quit bool, err error) {
	rec := Decision{Kind: "decision", Test: d.ID, At: opts.Today}
	trimmed := strings.TrimSpace(choice)
	switch strings.ToLower(trimmed) {
	case "a":
		rec.Decision = "accepted"
	case "r":
		rec.Decision = "rejected"
	case "e":
		edit, err := promptEdit(prompt, d)
		if err != nil {
			return false, false, err
		}
		if edit == nil {
			return false, true, nil
		}
		// Accepting unchanged fields is the only representable empty edit.
		if edit.empty() {
			rec.Decision = "accepted"
		} else {
			rec.Decision, rec.Edit = "edited", edit
			if prompt.Guided {
				fmt.Fprint(opts.Out, "\n  Preview  ")
				printDraft(opts.Out, edit.Apply(d), finding)
			}
		}
	case "s", "":
		fmt.Fprintln(opts.Out, "  skipped.")
		return true, false, nil
	case "q":
		return false, true, nil
	default:
		return false, false, fmt.Errorf("unrecognised choice %q", trimmed)
	}
	if save, quit := prompt.Confirm(d.ID, rec.Decision); !save {
		if !quit && rec.Edit != nil {
			fmt.Fprint(opts.Out, "\n  Original  ")
			printDraft(opts.Out, d, finding)
		}
		return false, quit, nil
	}
	if err := record(opts, d, rec); err != nil {
		return true, false, err
	}
	if strings.EqualFold(trimmed, "e") && rec.Edit == nil {
		fmt.Fprintln(opts.Out, "  no changes; recorded as accepted.")
	}
	return true, false, nil
}

// promptEdit asks for each editable field in turn, showing the current value; a
// blank answer keeps it. steps are read a line at a time until a blank line, and
// a blank first line keeps the current steps. The returned edit names only the
// fields the operator actually replaced. A nil edit stops the walk.
func promptEdit(w *session.Prompt, d Draft) (*Edit, error) {
	e := &Edit{}

	fmt.Fprintf(w, "  title [%s]: ", orPlaceholder(d.Title, "no title"))
	title, ok := w.Line()
	if !ok {
		return nil, nil
	}
	if t := strings.TrimSpace(title); t != "" {
		e.Title = &t
	}

	fmt.Fprintln(w, "  steps (one per line, blank line ends; a blank first line keeps them):")
	var steps []string
	// typed counts every step the operator actually entered; steps stops growing
	// one past the cap. The two differ precisely when the input is over-long, and
	// the refusal below reports typed — reporting len(steps) would say "33
	// entries" to someone who typed forty, naming a number they never chose.
	typed := 0
	for {
		fmt.Fprint(w, "    ")
		line, ok := w.Line()
		if !ok {
			return nil, nil
		}
		s := strings.TrimSpace(line)
		if s == "" {
			break
		}
		typed++
		// Read to the terminating blank line whatever the count, so the rest of the
		// operator's typing is never left behind to be consumed as the next
		// prompt's answer, but hold the slice one past the cap so an absurd paste
		// cannot grow it without bound.
		if len(steps) <= maxSteps {
			steps = append(steps, s)
		}
	}
	// Checked here rather than left to checkEdit, which can only see the truncated
	// slice. The message is checkEdit's, so both paths refuse in one voice.
	if typed > maxSteps {
		return nil, tooManySteps(typed)
	}
	if len(steps) > 0 {
		e.Steps = &steps
	}

	fmt.Fprintf(w, "  expected [%s]: ", orPlaceholder(d.Expected, "no expected behaviour"))
	expected, ok := w.Line()
	if !ok {
		return nil, nil
	}
	if t := strings.TrimSpace(expected); t != "" {
		e.Expected = &t
	}

	fmt.Fprintf(w, "  observed [%s]: ", orPlaceholder(d.Observed, "no observed behaviour"))
	observed, ok := w.Line()
	if !ok {
		return nil, nil
	}
	if t := strings.TrimSpace(observed); t != "" {
		e.Observed = &t
	}

	if e.empty() {
		return e, nil
	}
	if err := checkEdit(e); err != nil {
		return nil, err
	}
	// Pasting the current text or steps back into the prompts is the same
	// acceptance as leaving every prompt blank.
	if SameIdentity(e.Apply(d), d) {
		return &Edit{}, nil
	}
	return e, nil
}

func record(opts ReviewOptions, judged Draft, rec Decision) error {
	if err := appendDecision(opts.Dir, rec, &judged, rec.Test); err != nil {
		// Wrapped so walk can distinguish a lost decision from a mistyped
		// keystroke; see errPersist.
		return fmt.Errorf("%w: %v", errPersist, err)
	}
	return session.ConfirmReview(opts.Out, "  "+describe(rec))
}

// AppendDecision appends one decision record to tests.jsonl without touching any
// existing line (append-only; the latest decision wins for display). The draft
// line is never rewritten, which is what keeps a draft's id, finding, session,
// severity, and rationale_quote unreachable by any later write.
//
// The dangerous part of the write lives once in session.AppendRecord, shared with
// the verdicts findings.jsonl holds; this function supplies the vocabulary and
// the target re-check.
//
// expect, when non-nil, is the draft the operator was shown when they made this
// decision. session.AppendRecord runs the Verify closure over the current drafts
// under its lock and refuses if the targeted id is gone or now names a different
// draft: `review -kind tests` snapshots the drafts once and then blocks on the
// operator, a concurrent `draft-tests -ingest` may truncate-and-rewrite in that
// gap (permitted until the first decision exists), and draft ids restart at
// T-001 — so without the re-check a decision would silently attach to a different
// draft.
func AppendDecision(dir string, d Decision, expect *Draft) error {
	return appendDecision(dir, d, expect, "")
}

func appendDecision(dir string, d Decision, expect *Draft, pending string) error {
	b, err := json.Marshal(d)
	if err != nil {
		return err
	}
	a := session.Append{
		Path:   filepath.Join(dir, session.TestsFile),
		Record: b,
		// The draft id is attacker-authorable in an exchanged session and the label
		// reaches the operator's terminal through cli.fail, so it is sanitised here
		// rather than inside the shared primitive, which never sees an id as such.
		Label: "decision for " + session.SafeText(d.Test),
		Kind:  "decision",
	}
	if expect != nil {
		judged := *expect
		a.Verify = func(current io.Reader) error { return verifyTarget(current, d, judged, pending) }
	}
	return session.AppendRecord(a)
}

// verifyTarget re-reads the drafts currently in the locked tests.jsonl
// (session.AppendRecord hands it a reader over the file's contents, taken under
// the append lock) and confirms the decision d still applies to the draft expect
// — the one the operator was shown.
func verifyTarget(current io.Reader, d Decision, expect Draft, pending string) error {
	drafts, _, err := parseRecords(current, session.TestsFile, session.SafeText(d.Test), pending)
	if err != nil {
		return err
	}
	cur := draftByID(drafts, d.Test)
	if cur == nil {
		return fmt.Errorf("test draft %s is no longer in %s; it changed since review started — re-run `testimony review tests`",
			session.SafeText(d.Test), session.TestsFile)
	}
	if !SameIdentity(*cur, expect) {
		return fmt.Errorf("test draft %s changed since review started (a re-ingest rewrote %s); re-run `testimony review tests` before recording a decision",
			session.SafeText(d.Test), session.TestsFile)
	}
	return nil
}

// printDraft writes a draft to the operator's terminal. Every
// attacker-influenceable field (a draft in a downloaded session is untrusted) is
// passed through session.SafeText first, so embedded ESC/ANSI or control bytes
// cannot manipulate the terminal, and presence is decided on the rendered form so
// a value that strips to nothing falls through to a placeholder rather than
// printing as a blank. f is the source finding when it is still readable: it
// supplies the type and the clock, and its absence degrades to placeholders
// rather than blocking the decision.
func printDraft(w io.Writer, d Draft, f *analyze.Finding) {
	typ, at := "—", "--:--"
	if f != nil {
		typ, at = orPlaceholder(f.Type, "—"), session.Clock(f.T)
	}
	fmt.Fprintf(w, "%s — from %s (%s, severity %d), [%s]\n",
		session.SafeText(d.ID), session.SafeText(d.Finding), typ, d.Severity, at)
	fmt.Fprintf(w, "  %s\n", orPlaceholder(d.Title, "no title"))
	fmt.Fprintln(w, "  steps:")
	if len(d.Steps) == 0 {
		fmt.Fprintln(w, "    (none)")
	}
	for i, s := range d.Steps {
		fmt.Fprintf(w, "    %d. %s\n", i+1, orPlaceholder(s, "—"))
	}
	fmt.Fprintf(w, "  expected: %s\n", orPlaceholder(d.Expected, "no expected behaviour"))
	fmt.Fprintf(w, "  observed: %s\n", orPlaceholder(d.Observed, "no observed behaviour"))
	fmt.Fprintf(w, "  “%s”\n", orPlaceholder(d.RationaleQuote, "no quote"))
}

// describe echoes a recorded decision to the operator's terminal. Its fields
// derive from an attacker-authorable draft id in a downloaded session, so each is
// passed through SafeText — matching printDraft and review.describe.
func describe(d Decision) string {
	return fmt.Sprintf("recorded: %s %s (%s)",
		session.SafeText(d.Test), session.SafeText(d.Decision), session.SafeText(d.At))
}

// orPlaceholder renders untrusted text for the terminal, falling back to a
// placeholder when it renders as nothing (empty, whitespace-only, or
// invisible-only Unicode) — the review.printFinding pattern, applied to every
// field of a draft because ParseRecords validates none of them.
func orPlaceholder(s, placeholder string) string {
	t := session.SafeText(s)
	if strings.TrimSpace(t) == "" {
		return placeholder
	}
	return t
}
