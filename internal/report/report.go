// Package report renders a merged timeline as a human-readable Markdown
// session report. The report is the raw aligned record; structured findings
// arrive with the analysis layer (architecture note §7).
package report

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"path/filepath"
	"sort"
	"strings"

	"github.com/intentdriven/Testimony/internal/analyze"
	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
)

// DefaultWindow is the speech-to-event join window in seconds.
const DefaultWindow = 2.5

// LockInputs protects a standalone report from a concurrent merge or
// verdict. A full ZIP already holds these locks. The caller must release
// before sending the document or writing a confirmation to the terminal.
func LockInputs(dir string) (release func(), err error) {
	pipeline, err := session.LockPipeline(dir)
	if err != nil {
		return nil, err
	}
	// Missing and unreadable findings are nonfatal. renderFindings
	// includes an availability notice for either case.
	findings, err := session.OpenFileNoFollowRead(filepath.Join(dir, session.FindingsFile))
	if err != nil {
		return func() { pipeline.Close() }, nil
	}
	if err := session.LockReviewRead(findings); err != nil {
		findings.Close()
		pipeline.Close()
		return nil, err
	}
	return func() {
		findings.Close()
		pipeline.Close()
	}, nil
}

// Save keeps one evidence snapshot through publication of report.md.
func Save(dir string, window float64) (string, error) {
	release, err := LockInputs(dir)
	if err != nil {
		return "", err
	}
	defer release()
	path := filepath.Join(dir, session.ReportFile)
	if _, err := session.CheckOutput(path); err != nil {
		return "", err
	}
	md, err := Render(dir, window)
	if err != nil {
		return "", err
	}
	return path, session.WriteStringAtomicNoFollow(path, md, 0o644)
}

// Render reads manifest + timeline from dir and returns the Markdown report.
// window is the utterance↔event join window in seconds.
func Render(dir string, window float64) (string, error) {
	md, _, err := render(context.Background(), dir, window, mergedReport)
	return md, err
}

// RenderExport also covers recordings saved before the first merge. A
// damaged timeline is still an error, never a reason to omit evidence.
// The recordingOnly result describes the exact document that was rendered.
func RenderExport(ctx context.Context, dir string) (md string, recordingOnly bool, err error) {
	return render(ctx, dir, DefaultWindow, exportReport)
}

// CheckExport validates the same required inputs as RenderExport without
// retaining rows or formatting Markdown. A ZIP preflight needs no body length.
func CheckExport(ctx context.Context, dir string) error {
	_, _, err := render(ctx, dir, DefaultWindow, checkExport)
	return err
}

type renderMode uint8

const (
	mergedReport renderMode = iota
	exportReport
	checkExport
)

func render(ctx context.Context, dir string, window float64, mode renderMode) (string, bool, error) {
	if err := ctx.Err(); err != nil {
		return "", false, err
	}
	man, err := session.LoadManifest(dir)
	if err != nil {
		return "", false, err
	}
	var rows reportTimeline
	if mode == checkExport {
		err = timeline.ScanEntriesContext(ctx, dir, func(timeline.Entry, int) {})
	} else {
		rows, err = readTimeline(ctx, dir)
	}
	recordingOnly := mode != mergedReport && errors.Is(err, fs.ErrNotExist) && session.HasRecording(dir)
	if err != nil && !recordingOnly {
		return "", false, err
	}
	if mode == checkExport {
		return "", recordingOnly, ctx.Err()
	}
	events := rows.events
	var b strings.Builder
	b.Grow(min(rows.estimatedBytes+512, session.MaxJSONLBytes))
	fmt.Fprintf(&b, "# Session report — %s\n\n", mdOrDash(man.Session))
	fmt.Fprintf(&b, "**App:** %s · **Participant:** %s", mdOrDash(man.App), mdOrDash(man.Participant))
	if !recordingOnly {
		fmt.Fprintf(&b, " · **Duration:** %s · **Utterances:** %d · **Events:** %d", session.Clock(rows.end), len(rows.speech), len(events))
	}
	b.WriteString("\n\n")
	// Presence is decided per task on its rendered form, not raw emptiness
	// (the findingAnchor/writeEventLine pattern): a manifest's tasks are
	// operator-supplied and unvalidated by session.SaveManifest, so a
	// whitespace-only or invisible-only-Unicode entry must not render as a
	// bare "; " separator with nothing either side.
	var tasks []string
	for _, task := range man.Tasks {
		if rendered := inlineOr(task, ""); rendered != "" {
			tasks = append(tasks, rendered)
		}
	}
	if len(tasks) > 0 {
		fmt.Fprintf(&b, "**Tasks:** %s\n\n", strings.Join(tasks, "; "))
	}
	// Keep these links relative so they also work in an extracted ZIP.
	var sources []string
	for _, source := range []struct{ name, label string }{
		{session.TranscriptFile, "Transcript"},
		{session.AudioFile, "Audio"},
		{session.ScreenFile, "Screen recording"},
		{session.ScreenWebMFile, "Screen recording"},
	} {
		if session.HasFile(dir, source.name) {
			sources = append(sources, "["+source.label+"]("+source.name+")")
		}
	}
	if len(sources) != 0 {
		fmt.Fprintf(&b, "**Session files:** %s\n\n", strings.Join(sources, " · "))
	}
	b.WriteString("## Timeline\n\n")
	if recordingOnly {
		b.WriteString("_Timeline unavailable. This recording has no saved timeline._\n")
		return b.String(), true, nil
	}

	if err := writeTimeline(ctx, &b, rows, window); err != nil {
		return "", false, err
	}

	b.WriteString("\n## Findings\n\n")
	renderFindings(ctx, &b, dir)
	if err := ctx.Err(); err != nil {
		return "", false, err
	}
	return b.String(), false, nil
}

// writeTimeline keeps large event groups interruptible even when there
// is only one utterance or the recording contains no speech.
func writeTimeline(ctx context.Context, b *strings.Builder, rows reportTimeline, window float64) error {
	events := rows.events
	usedEvent := make([]bool, len(events))
	ei := 0 // index into events, for standalone (unattached) ones
	flushStandaloneBefore := func(t float64) error {
		for ei < len(events) && events[ei].at < t {
			if err := ctx.Err(); err != nil {
				return err
			}
			if !usedEvent[ei] {
				writeEventLine(b, events[ei])
			}
			ei++
		}
		return nil
	}

	// Both streams are sorted, so the lower bound never moves backwards.
	// Mark this span before flushing earlier standalone events: an event
	// just before speech can belong to it. First matching utterance wins.
	next := 0
	for _, u := range rows.speech {
		if err := ctx.Err(); err != nil {
			return err
		}
		lo, hi := timeline.WindowBounds(u.at, u.end, window)
		for next < len(events) && events[next].at < lo {
			next++
		}
		start := next
		for next < len(events) && events[next].at <= hi {
			usedEvent[next] = true
			next++
		}
		if err := flushStandaloneBefore(u.at); err != nil {
			return err
		}
		b.WriteString("\n**[")
		b.WriteString(session.Clock(u.at))
		b.WriteString("] ")
		b.WriteString(u.speaker)
		b.WriteString(":** “")
		b.WriteString(u.text)
		b.WriteString("”\n")
		for _, e := range events[start:next] {
			if err := ctx.Err(); err != nil {
				return err
			}
			b.WriteString("  ")
			writeEventLine(b, e)
		}
	}
	// Flush every remaining standalone event. The sentinel is +Inf, not a finite
	// literal: an earlier 1e18 bound silently dropped any event whose t was at or
	// past it (reachable from a hand-authored timeline.jsonl), omitting evidence
	// from the report while merge and report both exited 0. Every JSON-decodable t
	// is finite and so strictly less than +Inf, so this flushes all of them.
	return flushStandaloneBefore(math.Inf(1))
}

// renderFindings appends the Findings section: the provenance line, then the
// findings grouped by effective status. When no findings file exists it leaves
// a short, non-fatal notice — and no provenance line, since there is no file to
// have a provenance. Report reads only derived text; it never touches media.
func renderFindings(ctx context.Context, b *strings.Builder, dir string) {
	prov, findings, verdicts, err := analyze.LoadContext(ctx, dir)
	if ctx.Err() != nil {
		return
	}
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			b.WriteString("_No findings yet — run `testimony analyze` then `testimony review`._\n")
			return
		}
		// The raw error carries the joined filesystem path (an absolute one when the
		// operator passed an absolute -session), which on macOS embeds the username,
		// and it is the one string in this function not passed through SafeText. The
		// report is the human-facing artefact a session directory is built to share,
		// so leaking that path — or unescaped control bytes from a malformed line —
		// into it is an info-disclosure the generic notice avoids; the detailed error
		// still surfaces on stderr when the operator re-runs analyze or review.
		b.WriteString("_Findings unavailable: findings.jsonl could not be read (run `testimony analyze`/`review` to see why)._\n")
		return
	}

	renderProvenance(b, prov)

	eff := analyze.EffectiveStatus(findings, verdicts)
	byStatus := map[string][]analyze.Finding{}
	for _, f := range findings {
		s := eff[f.ID].Value
		byStatus[s] = append(byStatus[s], f)
	}

	groups := []struct{ key, heading string }{
		{"confirmed", "Confirmed"},
		{"unverified", "Unverified"},
		{"duplicate", "Duplicate"},
		{"rejected", "Rejected"},
	}
	for _, g := range groups {
		group := byStatus[g.key]
		sort.Slice(group, func(i, j int) bool { return group[i].ID < group[j].ID })
		fmt.Fprintf(b, "### %s (%d)\n\n", g.heading, len(group))
		if len(group) == 0 {
			b.WriteString("_None._\n\n")
			continue
		}
		for _, f := range group {
			if ctx.Err() != nil {
				return
			}
			// The type and quote may be blank even after a successful load.
			quote := inlineOr(f.Quote, "no quote")
			fmt.Fprintf(b, "- **%s** %s · severity %d · [%s] — “%s” — %s",
				mdInline(f.ID), mdOrDash(f.Type), f.Severity, session.Clock(f.T), quote, findingAnchor(f))
			// Omit invisible fields and the punctuation that goes with them.
			st := eff[f.ID]
			if at := inlineOr(st.At, ""); at != "" {
				if of := inlineOr(st.Of, ""); of != "" {
					fmt.Fprintf(b, " · %s of %s (%s)", mdInline(st.Value), of, at)
				} else {
					fmt.Fprintf(b, " · %s (%s)", mdInline(st.Value), at)
				}
			}
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
}

// renderProvenance writes the one line that says what produced these findings,
// directly under the Findings heading and above the first status group.
//
// The wording is load-bearing, not decoration. The report is the artefact that
// travels — to a co-author, an archive, an ethics reviewer — and the record is
// the operator's declaration, which Testimony has no way to verify: the CLI
// never calls a model and cannot observe where the emitted request ran. "(as
// declared at ingest)" is what keeps the line from reading as though the tool
// measured it.
//
// backend is rendered from a switch on the closed enum rather than from the
// parsed string, so no untrusted byte reaches that position at all — analyze's
// reader has already dropped any record whose backend is outside the set, and
// this switch means even a future widening of that set cannot leak raw bytes
// here. Every other field is operator-supplied or hand-editable text and takes
// the same sink defence the rest of this file applies: presence is decided on
// the rendered form, never on raw emptiness.
func renderProvenance(b *strings.Builder, p *analyze.Provenance) {
	if p == nil {
		// No provenance record: a findings.jsonl written before the record existed,
		// one assembled by hand, or one whose only provenance line carried a backend
		// no reader can interpret. Saying so plainly is the truthful fallback.
		b.WriteString("_Provenance: not recorded._\n\n")
		return
	}
	var backend string
	switch p.Backend {
	case analyze.BackendLocal:
		backend = "local backend"
	case analyze.BackendCloud:
		backend = "cloud backend"
	default:
		backend = "backend not recorded"
	}
	model := "model not recorded"
	if !session.CodeRendersEmpty(p.Model) {
		model = "model " + mdCode(p.Model)
	}
	rubric := "rubric not recorded"
	if !session.CodeRendersEmpty(p.Rubric) {
		rubric = "rubric " + mdCode(p.Rubric)
	}
	fmt.Fprintf(b, "_Provenance (as declared at ingest): %s · %s · %s", backend, model, rubric)
	// The date clause is dropped entirely when it renders to nothing, rather than
	// printed blank — the same rule the verdict suffix above follows for its own
	// at/of fields.
	if at := inlineOr(p.At, ""); at != "" {
		fmt.Fprintf(b, " · ingested %s", at)
	}
	b.WriteString("._\n\n")
}

// findingAnchor renders a finding's on-screen anchor: the ui selector (in
// backticks) and route when present, else the evidence ids.
//
// Presence is decided on the rendered form, not the raw one (codeRendersEmpty/
// inlineRendersEmpty): a selector or route that is non-empty raw but renders
// to nothing or to whitespace only (invisible-only Unicode, a selector of
// backticks alone, or literal whitespace) must fall through to the evidence
// ids rather than render a blank or whitespace-only anchor with no fallback.
// The evidence ids themselves are filtered the same way: an id that renders
// to nothing is dropped, and an evidence list with no renderable id left
// falls back to "no evidence" rather than the dangling "evidence " label.
func findingAnchor(f analyze.Finding) string {
	if f.UI != nil {
		var parts []string
		if !session.CodeRendersEmpty(f.UI.Selector) {
			parts = append(parts, mdCode(f.UI.Selector))
		}
		if route := inlineOr(f.UI.Route, ""); route != "" {
			parts = append(parts, route)
		}
		if len(parts) > 0 {
			return strings.Join(parts, " ")
		}
	}
	var ids []string
	for _, id := range f.Evidence {
		if !inlineRendersEmpty(id) {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return "no evidence"
	}
	return "evidence " + mdInline(strings.Join(ids, ", "))
}

type speechLine struct {
	at, end       float64
	speaker, text string
}

type eventLine struct {
	at                                 float64
	kind, selector, text, value, route string
}

type reportTimeline struct {
	speech         []*speechLine
	events         []*eventLine
	end            float64
	estimatedBytes int
}

// Reports join speech and events by position. Keep just the fields they
// display, without retaining word alignments, IDs or arbitrary payloads.
func readTimeline(ctx context.Context, dir string) (reportTimeline, error) {
	var rows reportTimeline
	var previous float64
	ordered := true
	err := timeline.ScanEntriesContext(ctx, dir, func(e timeline.Entry, n int) {
		if n > 1 && e.T < previous {
			ordered = false
		}
		previous = e.T
		end := e.T
		rows.estimatedBytes += 32
		if e.Src == "speech" {
			end = timeline.SpeechEnd(e)
			u := &speechLine{e.T, end, speaker(e), text(e)}
			rows.speech = append(rows.speech, u)
			rows.estimatedBytes += len(u.speaker) + len(u.text)
		} else {
			line := &eventLine{at: e.T}
			line.kind, _ = e.Payload["kind"].(string)
			line.selector, _ = e.Payload["selector"].(string)
			line.text = e.DisplayText()
			line.value, _ = e.Payload["value"].(string)
			line.route, _ = e.Payload["route"].(string)
			rows.events = append(rows.events, line)
			rows.estimatedBytes += len(line.kind) + len(line.selector) + len(line.text) + len(line.value) + len(line.route)
		}
		// A timeline may have only negative timestamps.
		if n == 1 || end > rows.end {
			rows.end = end
		}
	})
	if err != nil {
		return reportTimeline{}, err
	}
	if !ordered {
		sort.SliceStable(rows.speech, func(i, j int) bool { return rows.speech[i].at < rows.speech[j].at })
		sort.SliceStable(rows.events, func(i, j int) bool { return rows.events[i].at < rows.events[j].at })
	}
	return rows, nil
}

// mdInline neutralises the inline Markdown an attacker-authored string could
// otherwise smuggle into report.md, the shareable evidence artefact. session.SafeText
// already strips the C0/C1/bidi bytes and — decisively — the newlines that could forge
// block structure (a heading, a list item), so a sanitised string can never begin a
// line and only INLINE constructs remain reachable; SafeText passes their triggers
// (`\ ` * _ [ ] ( ) ! < > ~`, backtick included) through untouched. Without this an
// event or finding text of `![x](http://host/beacon.png)` renders a live remote image
// — a tracking/exfil beacon fired the instant the shared report is opened in any
// Markdown viewer — and `[label](http://host)` an active link disguised as evidence.
// Backslash-escaping each trigger renders it as literal text in a viewer and keeps it
// readable in source. Ordinary transcript, selector, and route text carries none of
// these bytes, so the report of a normal session is byte-for-byte unchanged.
// The escape set lives in session.SafeInline, shared with the emitted analysis
// request, so the two Markdown artefacts built from untrusted text cannot drift.
func mdInline(s string) string {
	return session.SafeInline(s)
}

// mdCode renders untrusted text inside a Markdown code span, where backslash escapes
// do not apply. session.SafeText leaves the backtick that would close the span early
// and let the tail render as active markup, so backticks are stripped from the span
// content (a real CSS selector or route never carries one); everything else is literal
// inside the span and needs no escaping.
func mdCode(s string) string {
	return "`" + strings.ReplaceAll(session.SafeText(s), "`", "") + "`"
}

// inlineRendersEmpty is session.CodeRendersEmpty's mdInline sibling: mdInline escapes
// a backtick rather than stripping it, so a lone backtick is meaningful,
// visible content there, unlike inside a code span.
func inlineRendersEmpty(s string) bool {
	return strings.TrimSpace(session.SafeText(s)) == ""
}

// inlineOr checks visibility on the escaped text so each field is rendered
// only once. Escaping Markdown never adds content to whitespace alone.
func inlineOr(s, fallback string) string {
	rendered := mdInline(s)
	if strings.TrimSpace(rendered) == "" {
		return fallback
	}
	return rendered
}

func speaker(u timeline.Entry) string {
	s, _ := u.Payload["speaker"].(string)
	return inlineOr(s, "P?")
}

func text(u timeline.Entry) string {
	s, _ := u.Payload["text"].(string)
	return inlineOr(s, "no words")
}

// writeEventLine renders one event. Every payload string is untrusted — an event's
// kind/selector/route/text/value come from the unauthenticated capture endpoint
// (or an attacker-authored timeline in a downloaded session) — so each is routed
// through mdInline (plain sinks) or mdCode (the selector code span). Both apply
// session.SafeText, stripping the control bytes that forge report structure or
// inject ANSI, and additionally neutralise the inline Markdown (an image beacon,
// an active link) that SafeText alone leaves intact.
func writeEventLine(b *strings.Builder, e *eventLine) {
	b.WriteString("- [")
	b.WriteString(session.Clock(e.at))
	b.WriteString("] ")
	b.WriteString(mdOrDash(e.kind))
	if sel := e.selector; !session.CodeRendersEmpty(sel) {
		b.WriteByte(' ')
		b.WriteString(mdCode(sel))
	}
	if t := inlineOr(e.text, ""); t != "" {
		b.WriteString(` "`)
		b.WriteString(t)
		b.WriteByte('"')
	}
	if v := inlineOr(e.value, ""); v != "" {
		b.WriteString(` value="`)
		b.WriteString(v)
		b.WriteByte('"')
	}
	if r := inlineOr(e.route, ""); r != "" {
		b.WriteString(" (")
		b.WriteString(r)
		b.WriteByte(')')
	}
	b.WriteByte('\n')
}

// mdOrDash uses the dash placeholder for empty or invisible fields.
func mdOrDash(s string) string {
	return inlineOr(s, "—")
}
