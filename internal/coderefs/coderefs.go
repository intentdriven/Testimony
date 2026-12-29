// Package coderefs implements the codebase-mapping layer: it emits a
// self-contained, host-delegated mapping request (a versioned rubric, the
// session context, the path to the application's repository, and each confirmed
// finding that carries a selector or route anchor together with its event
// window) and is the sole validation boundary for the model's answer, writing
// validated references to refs.jsonl. The CLI never calls a model, holds no
// keys, and adds no network dependency, exactly as for internal/analyze and
// internal/drafttests.
//
// Resolution is the host's job. The CLI hands over the anchor and the
// repository path; it never greps, never reads a router table, and never
// interprets the source. Its only reads of the repository are the existence and
// line-count checks at ingest, and it never writes into it.
//
// The step sits downstream of verification: a reference may only ever name a
// finding a human already confirmed, so a session with none is staged loudly
// rather than mapped. A reference is born a proposal — ingest forces every
// reference to status:"proposed" regardless of what the answer JSON claims — and
// the human's accept / reject decision is appended as a separate,
// non-destructive record, so the proposal and the decision both survive and the
// reference's link to its finding and session is unreachable by any later write.
package coderefs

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

// RubricVersion pins the mapping scheme so references are comparable across
// sessions and future rubric revisions are explicit.
const RubricVersion = "testimony-coderefs/v1"

// DefaultWindow is the event-window half-width, in seconds, that emit uses when
// the operator gives none and that render always uses: the issue draft's
// reproduction steps need exactly the window the test draft needs, so the
// default is drafttests' for the same reason (a repro needs the lead-up and the
// aftermath, not only the moment).
const DefaultWindow = 10

// maxPathBytes bounds a reference's repo-relative path. A real source path is
// tens of bytes; the bound stops a hostile answer from smuggling a reference
// that is individually well-formed yet serialises past the JSONL line limit its
// readers scan to.
const maxPathBytes = 512

// maxRefs bounds the number of references one answer may carry. A real answer
// holds a handful per finding; the bound is checked before any reference is
// validated, because validation reads the repository (an existence check and,
// with a line, a bounded file read per distinct path) and an answer is untrusted
// model output that could otherwise buy that work a hundred thousand times over
// from one file.
const maxRefs = session.MaxAnswerRows

// Ref is one proposed reference from a confirmed finding to a source location —
// one line of refs.jsonl. Reference lines carry no "kind" field; the schema is
// closed (ingest decodes with DisallowUnknownFields). Line is optional: 0 on
// disk means the reference names the file alone, and ingest never writes a 0
// line because a present line must be at least 1.
type Ref struct {
	ID      string `json:"id"`
	Finding string `json:"finding"`
	Session string `json:"session"`
	Path    string `json:"path"`
	Line    int    `json:"line,omitempty"`
	Role    string `json:"role"` // owner | handler | route | test
	Status  string `json:"status"`
}

// Decision is an appended, non-destructive human decision on a reference. It is
// discriminated by kind:"decision"; the last decision for a reference wins.
// Review cannot edit a path. Any decision, including rejection, prevents
// ingest from replacing the references in this file.
type Decision struct {
	Kind     string `json:"kind"` // literal "decision"
	Ref      string `json:"ref"`
	Decision string `json:"decision"` // accepted | rejected
	At       string `json:"at"`       // YYYY-MM-DD
}

// Status is a reference's effective status for display.
type Status struct {
	Value string // proposed | accepted | rejected
	At    string // decision date, when a decision exists
}

var (
	refIDRe      = regexp.MustCompile(`^R-\d{3}$`)
	decisionSet  = map[string]bool{"accepted": true, "rejected": true}
	roleSet      = map[string]bool{"owner": true, "handler": true, "route": true, "test": true}
	knownRubrics = map[string]bool{RubricVersion: true}
)

// IsRefID reports whether s is a well-formed reference id (R-NNN).
func IsRefID(s string) bool { return refIDRe.MatchString(s) }

// ParseDecisionFlag validates a -decision flag value against the closed enum.
func ParseDecisionFlag(s string) (string, error) {
	if !decisionSet[s] {
		return "", fmt.Errorf("invalid decision %q (want accepted|rejected)", s)
	}
	return s, nil
}

// Load reads refs.jsonl from dir, splitting reference lines from appended
// decision lines. A missing file returns an error satisfying fs.ErrNotExist so
// callers can render an absence notice.
func Load(dir string) ([]Ref, []Decision, error) {
	return LoadForSession(dir, session.Manifest{})
}

// LoadForSession reads the references using an already loaded session manifest.
func LoadForSession(dir string, man session.Manifest) ([]Ref, []Decision, error) {
	return session.LoadReviewRecords(dir, session.RefsFile, man, ParseRecords, func(p *Ref) (string, string) {
		return p.ID, p.Session
	})
}

// ParseRecords splits a refs.jsonl stream into reference and decision records,
// mirroring drafttests.ParseRecords rule for rule: blank lines are skipped, a
// decision carrying an out-of-enum value is ignored rather than applied, and the
// file is held to both the per-line and the total-size JSONL caps. name labels
// errors. AppendDecision uses the same parser to check the target through
// its own already-locked descriptor, so the re-check and the append observe the
// same file under one lock.
func ParseRecords(r io.Reader, name string) ([]Ref, []Decision, error) {
	return parseRecords(r, name, "", "")
}

// A nonempty target keeps only the reference needed under the append lock.
// All lines still pass the same decoding, size, and duplicate checks.
func parseRecords(r io.Reader, name, target, pending string) ([]Ref, []Decision, error) {
	var refs []Ref
	var decisions []Decision
	// Reference ids must be unique across the file: EffectiveStatus and refByID
	// both key on the id, so two references sharing one would collapse onto a
	// single status entry and the walk would only ever reach the first. Ids are
	// compared in their session.SafeText form, the form every surface renders
	// them in.
	seenID := map[string]bool{}
	sc := session.NewLineScanner(r, session.MaxJSONLLine, session.MaxJSONLBytes)
	// Decode each proposal and decision once. The pointer shadows the
	// required field so its absence remains distinguishable from zero.
	type record struct {
		Ref
		Decision
		Path *string `json:"path"`
	}
	type header = struct {
		Kind string  `json:"kind"`
		Path *string `json:"path"`
	}
	var probe record
	selectFields := func(h header) any {
		probe.Path = h.Path
		if h.Kind == "decision" {
			return &probe.Decision
		}
		if h.Path == nil {
			return nil
		}
		return &probe.Ref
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
			// The decision enum is closed (accepted|rejected). A decision carrying
			// any other value is not representable, so it is ignored rather than
			// applied: the reference keeps "proposed" and still appears in the
			// review queue instead of vanishing from every surface.
			if !decisionSet[d.Decision] {
				continue
			}
			if err := session.CheckPending(name, pending, d.Ref); err != nil {
				return nil, nil, err
			}
			if target == "" {
				decisions = append(decisions, d)
			}
			continue
		}
		// A line that is JSON null (or {}) decodes cleanly into a value-typed Ref
		// as its zero value, so a hand-edited or exchanged refs.jsonl carrying one
		// would silently inject a phantom reference into the review queue and the
		// render. probe.Path is a pointer for exactly this reason: every reference
		// this tool writes names a path, so its absence means the line was never a
		// reference at all.
		if probe.Path == nil {
			return nil, nil, fmt.Errorf("%s:%d: not a reference or decision record (missing path)", name, line)
		}
		ref := probe.Ref
		ref.Path = *probe.Path
		id := session.SafeText(ref.ID)
		if strings.TrimSpace(id) == "" {
			return nil, nil, fmt.Errorf("%s:%d: reference has no id; every reference must have a unique id", name, line)
		}
		if seenID[id] {
			return nil, nil, fmt.Errorf("%s:%d: duplicate reference id %q; each reference must have a unique id", name, line, ref.ID)
		}
		seenID[id] = true
		if target == "" || id == target {
			refs = append(refs, ref)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", name, err)
	}
	return refs, decisions, nil
}

// SameIdentity reports whether a and b are the same reference — equal in every
// field a human decision is recorded against. Status is excluded: it is the one
// field a decision is meant to change, and Ingest launders it to "proposed" on
// every written reference regardless. AppendDecision uses it under the append
// lock to confirm a decision still targets the reference the operator was
// shown, rather than a different one a concurrent re-ingest slid under the same
// id.
func SameIdentity(a, b Ref) bool {
	a.Status, b.Status = "", ""
	return reflect.DeepEqual(a, b)
}

// EffectiveStatus maps each reference id to its effective status: every
// reference starts "proposed"; decision records are applied in file order and
// the last one for an id wins. A decision naming an unknown reference is
// ignored for display. The review walk (to pick the work queue) and the render
// (to label each reference) share this one helper.
func EffectiveStatus(refs []Ref, decisions []Decision) map[string]Status {
	m := make(map[string]Status, len(refs))
	for _, r := range refs {
		m[r.ID] = Status{Value: "proposed"}
	}
	for _, d := range decisions {
		if _, ok := m[d.Ref]; !ok {
			continue // a decision referencing an unknown reference is ignored for display
		}
		m[d.Ref] = Status{Value: d.Decision, At: d.At}
	}
	return m
}

// refByID returns a pointer to the reference with the given id, or nil. Ids are
// compared in their session.SafeText form, matching ParseRecords' load-time
// uniqueness check: a reference's id renders through SafeText everywhere it is
// shown, so an operator matching it via -ref only ever has the rendered form to
// type. The returned pointer is into a copy, safe to retain.
func refByID(refs []Ref, id string) *Ref {
	want := session.SafeText(id)
	for i := range refs {
		if session.SafeText(refs[i].ID) == want {
			r := refs[i]
			return &r
		}
	}
	return nil
}

// hasAnchor reports whether f carries something the mapping step can hand over:
// a selector or a route that renders as non-empty. Presence is decided on the
// SafeText form, the form the request shows, so a selector that is non-empty
// raw but strips to nothing does not make a finding mappable on the strength of
// an anchor the host would never see. A terminal finding carries no ui at all
// and is the subject of its own intent (itd-2609152113364815).
func hasAnchor(f analyze.Finding) bool {
	if f.UI == nil {
		return false
	}
	return strings.TrimSpace(session.SafeText(f.UI.Selector)) != "" ||
		strings.TrimSpace(session.SafeText(f.UI.Route)) != ""
}

// findingCounts renders the by-status tally the no-mappable-finding refusal
// names. The confirmed count carries the anchored count beside it, so an
// operator can tell a session with no confirmed finding from one whose confirmed
// findings carry no selector or route.
func findingCounts(findings []analyze.Finding, eff map[string]analyze.Status) string {
	n := map[string]int{}
	anchored := 0
	for _, f := range findings {
		st := eff[f.ID].Value
		n[st]++
		if st == "confirmed" && f.Mode != "B" && hasAnchor(f) {
			anchored++
		}
	}
	return fmt.Sprintf("%d findings: %d confirmed (%d with a selector or route), %d unverified, %d duplicate, %d rejected",
		len(findings), n["confirmed"], anchored, n["unverified"], n["duplicate"], n["rejected"])
}

// refCounts is findingCounts' sibling for the nothing-to-render refusal.
func refCounts(refs []Ref, decisions []Decision) string {
	eff := EffectiveStatus(refs, decisions)
	n := map[string]int{}
	for _, r := range refs {
		n[eff[r.ID].Value]++
	}
	return fmt.Sprintf("%d references: %d accepted, %d proposed, %d rejected",
		len(refs), n["accepted"], n["proposed"], n["rejected"])
}

// ErrNoMappableFindings marks the refusal that stages an empty mapping step
// loudly: a session with no confirmed finding that carries a selector or route
// has nothing a reference could legally name, so emit and ingest both refuse,
// name the finding count by status, and write nothing. It is a sentinel so a
// caller can tell a well-formed invocation whose work cannot be done from a
// genuine failure; the CLI maps both to exit 1.
var ErrNoMappableFindings = errors.New("no mappable finding")

// ErrNoMappedFindings is its render-side twin: refs.jsonl names no finding that
// is present in findings.jsonl, so the issue draft would be an empty document,
// and writing one over an existing file (with -out) would erase it.
var ErrNoMappedFindings = errors.New("no mapped finding to render")

func noMappableFindings(dir string, findings []analyze.Finding, eff map[string]analyze.Status) error {
	hint := analyze.ConfirmationHint(dir, findings, eff, hasAnchor)
	if hint == "" {
		return fmt.Errorf("%w in %s; mapping requires a confirmed finding with a selector or route from the application under test (mode B is excluded)",
			ErrNoMappableFindings, findingCounts(findings, eff))
	}
	return fmt.Errorf("%w in %s; a finding is mappable when its verdict is confirmed and it carries a selector or route (%s)",
		ErrNoMappableFindings, findingCounts(findings, eff), hint)
}

func noMappedFindings(dir string, refs []Ref, decisions []Decision) error {
	if len(decisions) != 0 {
		return fmt.Errorf("%w (%s, none naming a finding in %s); %s contains decisions and cannot be replaced by ingest. Check that the files belong to the same session",
			ErrNoMappedFindings, refCounts(refs, decisions), session.FindingsFile, session.RefsFile)
	}
	return fmt.Errorf("%w (%s, none naming a finding in %s); ingest a mapping answer with `testimony map code -session %s -repo DIR -ingest FILE` first",
		ErrNoMappedFindings, refCounts(refs, decisions), session.FindingsFile, session.ShellPath(dir))
}

// loadRefs reads the session's references and decisions, hinting to run
// `map -ingest` first when there is no refs.jsonl yet.
func loadRefs(dir string, man session.Manifest) ([]Ref, []Decision, error) {
	refs, decisions, err := LoadForSession(dir, man)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil, fmt.Errorf("no %s (run `testimony map code -ingest FILE -repo DIR -session %s` first)", session.RefsFile, session.ShellPath(dir))
		}
		return nil, nil, err
	}
	return refs, decisions, nil
}
