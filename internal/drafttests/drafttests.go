// Package drafttests implements the regression-test drafting layer: it emits a
// self-contained, host-delegated drafting request (a versioned rubric, the
// session context, and each confirmed finding with its event window) and is the
// sole validation boundary for the model's answer, writing validated drafts to
// tests.jsonl. The CLI never calls a model, holds no keys, and adds no network
// dependency, exactly as for internal/analyze.
//
// The step sits downstream of verification: a draft may only ever reference a
// finding a human already confirmed, so a session with none is staged loudly
// rather than drafted from. A draft is born a proposal — ingest forces every
// draft to status:"proposed" regardless of what the answer JSON claims — and the
// human's accept / edit / reject decision is appended as a separate,
// non-destructive record, so the drafted proposal and the decision both survive
// and the draft's link to its source finding and session is unreachable by any
// later write.
package drafttests

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"reflect"
	"regexp"
	"strings"

	"github.com/intentdriven/Testimony/internal/analyze"
	"github.com/intentdriven/Testimony/internal/session"
)

// RubricVersion pins the drafting scheme so drafts are comparable across
// sessions and future rubric revisions are explicit.
const RubricVersion = "testimony-testdraft/v1"

// maxTitle and maxSteps bound the two free-text fields that carry no other
// limit. A genuine test case names itself in one line and reproduces in a
// handful of actions; the bounds stop a hostile answer from smuggling a draft
// that is individually well-formed yet serialises past the JSONL line limit its
// readers scan to, and keep the rendered test plan readable.
const (
	maxTitle = 200
	maxSteps = 32
)

// Draft is one proposed regression test — one line of tests.jsonl. Draft lines
// carry no "kind" field; the schema is closed (ingest decodes with
// DisallowUnknownFields).
type Draft struct {
	ID             string   `json:"id"`
	Finding        string   `json:"finding"`
	Session        string   `json:"session"`
	Title          string   `json:"title"`
	Steps          []string `json:"steps"`
	Expected       string   `json:"expected"`
	Observed       string   `json:"observed"`
	RationaleQuote string   `json:"rationale_quote"`
	Severity       int      `json:"severity"`
	Status         string   `json:"status"`
}

// Decision is an appended, non-destructive human decision on a draft. It is
// discriminated by kind:"decision"; the last decision for a draft wins.
type Decision struct {
	Kind     string `json:"kind"` // literal "decision"
	Test     string `json:"test"`
	Decision string `json:"decision"` // accepted | edited | rejected
	At       string `json:"at"`       // YYYY-MM-DD
	Edit     *Edit  `json:"edit,omitempty"`
}

// Edit is the closed subset of a draft's fields a human decision may replace.
// It deliberately cannot reach id, finding, session, severity, or
// rationale_quote. These fields tie the draft to its evidence. Any decision,
// including rejection, prevents ingest from replacing the drafts in this file.
// Each field is a pointer so an absent member stays distinguishable from one
// present but empty — an empty replacement is refused rather than silently
// treated as "keep".
type Edit struct {
	Title    *string   `json:"title,omitempty"`
	Steps    *[]string `json:"steps,omitempty"`
	Expected *string   `json:"expected,omitempty"`
	Observed *string   `json:"observed,omitempty"`
}

// Status is a draft's effective status for display.
type Status struct {
	Value string // proposed | accepted | edited | rejected
	At    string // decision date, when a decision exists
	Edit  *Edit  // the winning decision's replacement fields, when Value == "edited"
}

var (
	draftIDRe    = regexp.MustCompile(`^T-\d{3}$`)
	decisionSet  = map[string]bool{"accepted": true, "edited": true, "rejected": true}
	knownRubrics = map[string]bool{RubricVersion: true}
)

// IsDraftID reports whether s is a well-formed draft id (T-NNN).
func IsDraftID(s string) bool { return draftIDRe.MatchString(s) }

// ParseDecisionFlag validates a -decision flag value against the closed enum.
func ParseDecisionFlag(s string) (string, error) {
	if !decisionSet[s] {
		return "", fmt.Errorf("invalid decision %q (want accepted|edited|rejected)", s)
	}
	return s, nil
}

// Load reads tests.jsonl from dir, splitting draft lines from appended decision
// lines. A missing file returns an error satisfying fs.ErrNotExist so callers
// can render an absence notice.
func Load(dir string) ([]Draft, []Decision, error) {
	return LoadForSession(dir, session.Manifest{})
}

// LoadForSession reads the drafts using an already loaded session manifest.
func LoadForSession(dir string, man session.Manifest) ([]Draft, []Decision, error) {
	return session.LoadReviewRecords(dir, session.TestsFile, man, ParseRecords, func(p *Draft) (string, string) {
		return p.ID, p.Session
	})
}

// ParseRecords splits a tests.jsonl stream into draft and decision records,
// mirroring analyze.ParseRecords rule for rule: blank lines are skipped, a
// decision carrying an out-of-enum value is ignored rather than applied, and the
// file is held to both the per-line and the total-size JSONL caps. name labels
// errors. Load is ParseRecords over the on-disk file opened through the
// no-follow guard. AppendDecision uses the same parser to check the target
// through its own already-locked descriptor, so the re-check and the append
// observe the same file under one lock.
func ParseRecords(r io.Reader, name string) ([]Draft, []Decision, error) {
	return parseRecords(r, name, "", "")
}

// A nonempty target keeps only the draft needed under the append lock. All
// lines still pass the same decoding, size, and duplicate checks.
func parseRecords(r io.Reader, name, target, pending string) ([]Draft, []Decision, error) {
	var drafts []Draft
	var decisions []Decision
	// Draft ids must be unique across the file, for the reason finding ids must
	// be: EffectiveStatus and draftByID both key on the id, so two drafts sharing
	// one would collapse onto a single status entry — one decision painting both
	// drafts — and the walk would only ever reach the first. Ids are compared in
	// their session.SafeText form, the form every surface renders them in, so two
	// raw ids distinct only by stripped bytes count as the collision they display
	// as.
	seenID := map[string]bool{}
	sc := session.NewLineScanner(r, session.MaxJSONLLine, session.MaxJSONLBytes)
	// Decode each proposal and decision once. The pointer shadows the
	// required field so its absence remains distinguishable from zero.
	type record struct {
		Draft
		Decision
		Severity *int `json:"severity"`
	}
	type header = struct {
		Kind     string `json:"kind"`
		Severity *int   `json:"severity"`
	}
	var probe record
	selectFields := func(h header) any {
		probe.Severity = h.Severity
		if h.Kind == "decision" {
			return &probe.Decision
		}
		if h.Severity == nil {
			return nil
		}
		return &probe.Draft
	}
	line := 0
	for sc.Scan() {
		line++
		raw := sc.Bytes()
		if len(bytes.TrimSpace(raw)) == 0 {
			continue
		}
		if err := session.DecodeReviewRecord(raw, &probe, selectFields); err != nil {
			return nil, nil, fmt.Errorf("%s:%d: %w", name, line, err)
		}
		if probe.Kind == "decision" {
			d := probe.Decision
			// The decision enum is closed (accepted|edited|rejected). A decision
			// carrying any other value — a typo, an empty string, or a foreign value
			// from a shared or hand-edited session — is not representable, so it is
			// ignored rather than applied. The draft then keeps "proposed" and still
			// appears in the review queue, instead of landing in a status group
			// neither the walk nor the render shows and silently vanishing from both.
			if !decisionSet[d.Decision] {
				continue
			}
			if err := session.CheckPending(name, pending, d.Test); err != nil {
				return nil, nil, err
			}
			if target == "" {
				decisions = append(decisions, d)
			}
			continue
		}
		// A line that is JSON null (or {}) decodes cleanly into a value-typed Draft
		// as its zero value, so a hand-edited or exchanged tests.jsonl carrying one
		// would silently inject a phantom draft — id "", severity 0 — into the
		// review queue and the rendered plan. probe.Severity is a pointer for
		// exactly this reason (mirroring rawDraft and analyze's rawFinding): every
		// draft this tool ever writes restates its finding's severity, so its
		// absence means the line was never a draft at all.
		if probe.Severity == nil {
			return nil, nil, fmt.Errorf("%s:%d: not a test draft or decision record (missing severity)", name, line)
		}
		d := probe.Draft
		d.Severity = *probe.Severity
		id := session.SafeText(d.ID)
		// An empty (or whitespace-only) id is refused on its own terms rather than
		// folded into the duplicate check below: a draft's id is never optional, and
		// reporting the second one as `duplicate test draft id ""` would misname
		// what is actually wrong with the first.
		if strings.TrimSpace(id) == "" {
			return nil, nil, fmt.Errorf("%s:%d: test draft has no id; every draft must have a unique id", name, line)
		}
		if seenID[id] {
			return nil, nil, fmt.Errorf("%s:%d: duplicate test draft id %q; each draft must have a unique id", name, line, d.ID)
		}
		seenID[id] = true
		if target == "" || id == target {
			drafts = append(drafts, d)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", name, err)
	}
	return drafts, decisions, nil
}

// SameIdentity reports whether a and b are the same draft — equal in every field
// a human decision is recorded against. Status is excluded: it is the one field
// a decision is meant to change, and Ingest launders it to "proposed" on every
// written draft regardless. AppendDecision uses it under the append lock to
// confirm a decision still targets the draft the operator was shown, rather than
// a different draft a concurrent re-ingest slid under the same id.
func SameIdentity(a, b Draft) bool {
	a.Status, b.Status = "", ""
	return reflect.DeepEqual(a, b)
}

// EffectiveStatus maps each draft id to its effective status: every draft starts
// "proposed"; decision records are applied in file order and the last one for an
// id wins. A decision naming an unknown draft is ignored for display. This
// single helper is used by the review walk (to pick the work queue) and by the
// render (to pick which drafts belong in the plan, and which edit to apply).
func EffectiveStatus(drafts []Draft, decisions []Decision) map[string]Status {
	m := make(map[string]Status, len(drafts))
	for _, d := range drafts {
		m[d.ID] = Status{Value: "proposed"}
	}
	for _, dec := range decisions {
		if _, ok := m[dec.Test]; !ok {
			continue // a decision referencing an unknown draft is ignored for display
		}
		st := Status{Value: dec.Decision, At: dec.At}
		if dec.Decision == "edited" {
			st.Edit = dec.Edit
		}
		m[dec.Test] = st
	}
	return m
}

// Apply returns d with the edit's present members substituted, leaving every
// other field — and d itself — untouched. It is how an "edited" draft is
// rendered: the decision is a separate appended record, so the substitution is
// computed at render time and the draft line on disk is never rewritten.
func (e *Edit) Apply(d Draft) Draft {
	if e == nil {
		return d
	}
	if e.Title != nil {
		d.Title = *e.Title
	}
	if e.Steps != nil {
		d.Steps = append([]string(nil), (*e.Steps)...)
	}
	if e.Expected != nil {
		d.Expected = *e.Expected
	}
	if e.Observed != nil {
		d.Observed = *e.Observed
	}
	return d
}

// empty reports whether the edit names no member at all. An "edited" decision
// with an empty edit is not representable — it records a change that did not
// happen — so both the interactive and the non-interactive paths refuse it.
func (e *Edit) empty() bool {
	return e == nil || (e.Title == nil && e.Steps == nil && e.Expected == nil && e.Observed == nil)
}

// draftByID returns a pointer to the draft with the given id, or nil. Ids are
// compared in their session.SafeText form, matching ParseRecords' load-time
// uniqueness check and review.findByID: a draft's id renders through SafeText
// everywhere it is shown, so an operator matching it via -test only ever has the
// rendered form to type. The returned pointer is into a copy, safe to retain.
func draftByID(drafts []Draft, id string) *Draft {
	want := session.SafeText(id)
	for i := range drafts {
		if session.SafeText(drafts[i].ID) == want {
			d := drafts[i]
			return &d
		}
	}
	return nil
}

// findingCounts renders the by-status tally the no-confirmed-findings refusal
// names, so an operator staged empty can see why.
func findingCounts(findings []analyze.Finding, eff map[string]analyze.Status) string {
	n := map[string]int{}
	for _, f := range findings {
		n[eff[f.ID].Value]++
	}
	return fmt.Sprintf("%d findings: %d confirmed, %d unverified, %d duplicate, %d rejected",
		len(findings), n["confirmed"], n["unverified"], n["duplicate"], n["rejected"])
}

// ErrNoConfirmedFindings marks the refusal that stages an empty drafting step
// loudly: a session whose findings are all unverified, rejected, or duplicates
// has nothing a draft could legally reference, so emit and ingest both refuse,
// name the finding count by status, and write nothing. It is a sentinel so a
// caller can tell a well-formed invocation whose work cannot be done from a
// genuine failure; the CLI maps both to exit 1, the status such a refusal
// already takes, and does not branch on it.
var ErrNoConfirmedFindings = errors.New("no confirmed findings to draft tests from")

// ErrNoAcceptedDrafts is its render-side twin: a plan with no accepted or edited
// draft in it is an empty document, and writing one over an existing test plan
// (with -out) would erase it — the same reasoning behind the empty-answer
// refusal.
var ErrNoAcceptedDrafts = errors.New("no accepted test drafts to render")

func noConfirmedFindings(dir string, findings []analyze.Finding, eff map[string]analyze.Status) error {
	hint := analyze.ConfirmationHint(dir, findings, eff, nil)
	if hint == "" {
		hint = "drafting requires a finding from the application under test (mode B is excluded)"
	}
	return fmt.Errorf("%w (%s); %s", ErrNoConfirmedFindings, findingCounts(findings, eff), hint)
}

func noAcceptedDrafts(dir string, eff map[string]Status) error {
	n := map[string]int{}
	for _, st := range eff {
		n[st.Value]++
	}
	counts := fmt.Sprintf("%d drafts: %d accepted, %d edited, %d proposed, %d rejected",
		len(eff), n["accepted"], n["edited"], n["proposed"], n["rejected"])
	if n["proposed"] != 0 {
		return fmt.Errorf("%w (%s); accept one with `testimony review tests -session %s` first",
			ErrNoAcceptedDrafts, counts, session.ShellPath(dir))
	}
	if n["rejected"] != 0 {
		return fmt.Errorf("%w (%s); to correct a mistaken rejection, use `testimony review tests -session %s -test T-NNN -decision accepted`",
			ErrNoAcceptedDrafts, counts, session.ShellPath(dir))
	}
	return fmt.Errorf("%w (%s); check %s for missing drafts", ErrNoAcceptedDrafts, counts, session.TestsFile)
}

// loadDrafts reads the session's drafts and decisions, hinting to run
// `draft-tests -ingest` first when there is no tests.jsonl yet.
func loadDrafts(dir string, man session.Manifest) ([]Draft, []Decision, error) {
	drafts, decisions, err := LoadForSession(dir, man)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil, fmt.Errorf("no %s (run `testimony draft tests -ingest FILE -session %s` first)", session.TestsFile, session.ShellPath(dir))
		}
		return nil, nil, err
	}
	return drafts, decisions, nil
}
