package coderefs

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/intentdriven/Testimony/internal/analyze"
	"github.com/intentdriven/Testimony/internal/drafttests"
	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
)

// maxTitleRunes caps the derived issue title. A title is presentation, and an
// issue tracker truncates a long one anyway; the cap keeps the heading on one
// line whatever the quote's length.
const maxTitleRunes = 80

// Render returns one Markdown issue draft per mapped finding — a finding that
// at least one reference in refs.jsonl names — in finding-id order: a title
// derived from the finding, its anchor and clock, the participant's quote, the
// reproduction steps derived from the event window, and every reference for the
// finding with its current status, so a draft rendered before review is visibly
// unreviewed. Review does not gate the render.
//
// The title and the steps are derived by the CLI, not the model, because the
// render must work from the records alone and cannot invent a step. Steps the
// CLI derives are mechanical and may read flatly; that is the trade for a render
// that needs no second model round-trip.
//
// Nothing is written into the application's repository, and the render does
// not open it: it reads manifest.json, timeline.jsonl, findings.jsonl, and
// refs.jsonl only. The result is a hand-off artefact for the operator to file
// where they choose.
func Render(dir string) (string, error) {
	man, err := session.LoadManifest(dir)
	if err != nil {
		return "", err
	}
	findings, _, err := analyze.LoadFindings(dir)
	if err != nil {
		return "", err
	}
	refs, decisions, err := loadRefs(dir, man)
	if err != nil {
		return "", err
	}
	entries, err := analyze.LoadTimeline(dir)
	if err != nil {
		return "", err
	}
	eff := EffectiveStatus(refs, decisions)

	// Group references by finding, in finding-id order, keeping each group's
	// references in id order. A reference whose finding is no longer in
	// findings.jsonl (a hand-edited session) has nothing to render under and is
	// skipped; a file with no renderable finding is refused rather than rendered
	// empty.
	byFinding := map[string][]Ref{}
	for _, r := range refs {
		id := session.SafeText(r.Finding)
		byFinding[id] = append(byFinding[id], r)
	}
	var mapped []analyze.Finding
	for _, f := range findings {
		if _, ok := byFinding[session.SafeText(f.ID)]; ok {
			mapped = append(mapped, f)
		}
	}
	if len(mapped) == 0 {
		return "", noMappedFindings(dir, refs, decisions)
	}
	sort.Slice(mapped, func(i, j int) bool {
		return session.SafeText(mapped[i].ID) < session.SafeText(mapped[j].ID)
	})
	var b session.ModelDocument
	windows, descriptions := prepareIssueSteps(&b, entries, mapped)
	fmt.Fprintf(&b, "# Issue drafts — %s\n\n", mdOrNone(man.Session))
	fmt.Fprintf(&b, "Drafted from mapped findings in session %s (app %s, participant %s). %d of %d references accepted.\n\n",
		codeOrNone(man.Session), codeOrNone(man.App), codeOrNone(man.Participant), countAccepted(refs, eff), len(refs))

	for k, f := range mapped {
		if b.Err() != nil {
			return b.Result()
		}
		group := byFinding[session.SafeText(f.ID)]
		sort.SliceStable(group, func(i, j int) bool { return group[i].ID < group[j].ID })

		fmt.Fprintf(&b, "## %s — %s\n\n", mdInline(f.ID), title(f))
		fmt.Fprintf(&b, "**Severity** %d · **Anchor** %s · **At** [%s]\n\n", f.Severity, anchorLine(f), session.Clock(f.T))
		fmt.Fprintf(&b, "> “%s”\n> — %s, [%s]\n\n", mdOrPlaceholder(f.Quote, "no quote"), mdOrNone(man.Participant), session.Clock(f.T))

		b.WriteString("### Steps to reproduce\n\n")
		writeSteps(&b, windows[k], descriptions)
		b.WriteString("\n")

		b.WriteString("### Suspected files\n\n")
		var refIDs []string
		for _, r := range group {
			if b.Err() != nil {
				return b.Result()
			}
			st := eff[r.ID]
			loc := session.SafeText(r.Path)
			if r.Line > 0 {
				loc = fmt.Sprintf("%s:%d", loc, r.Line)
			}
			fmt.Fprintf(&b, "- %s (%s) — %s\n", mdCode(loc), mdOrDash(r.Role), decisionPhrase(st))
			refIDs = append(refIDs, mdCode(r.ID))
		}
		b.WriteString("\n")
		fmt.Fprintf(&b, "Session %s · finding %s · references %s\n", codeOrNone(man.Session), mdCode(f.ID), strings.Join(refIDs, ", "))
		if k < len(mapped)-1 {
			b.WriteString("\n")
		}
	}
	return b.Result()
}

func prepareIssueSteps(out *session.ModelDocument, entries []timeline.Entry, findings []analyze.Finding) ([][]timeline.Entry, map[*timeline.Entry]string) {
	windows := drafttests.Windows(entries, findings, DefaultWindow)
	for i, window := range windows {
		windows[i] = stepPrefix(window, findings[i].T)
	}
	estimate, mayOverlap := drafttests.WindowEstimate(windows, 320, 24)
	// Speech still contributes to the estimate but never prints as a step.
	// Limit the initial reservation even when many findings cite it.
	out.Grow(min(estimate, 256<<10))
	if mayOverlap {
		return windows, make(map[*timeline.Entry]string)
	}
	return windows, nil
}

// Windows are chronological. Exclude the aftermath before reserving space
// without scanning every shared window twice. Keep simultaneous events.
func stepPrefix(window []timeline.Entry, at float64) []timeline.Entry {
	if len(window) == 0 || window[len(window)-1].T <= at {
		return window
	}
	end := sort.Search(len(window), func(i int) bool { return window[i].T > at })
	return window[:end:end]
}

func countAccepted(refs []Ref, eff map[string]Status) int {
	n := 0
	for _, r := range refs {
		if eff[r.ID].Value == "accepted" {
			n++
		}
	}
	return n
}

// decisionPhrase renders a reference's current status for the suspected-files
// list: "accepted 2026-09-16", "rejected 2026-09-16", or "proposed".
func decisionPhrase(st Status) string {
	if st.Value == "proposed" || strings.TrimSpace(session.SafeText(st.At)) == "" {
		return mdOrDash(st.Value)
	}
	return mdInline(st.Value) + " " + mdInline(st.At)
}

// title derives the issue title from the finding: its type and the first clause
// of its quote, capped at maxTitleRunes. It is presentation, derived by the CLI
// so the render works from the records alone.
func title(f analyze.Finding) string {
	typ := strings.TrimSpace(session.SafeText(f.Type))
	if typ == "" {
		typ = "finding"
	}
	// The first clause is the text up to the first separator, skipping any
	// separators the quote opens with so a quote like ".NET crashed" does not
	// empty the clause and drop the title to the bare type.
	clause := strings.TrimLeft(strings.TrimSpace(session.SafeText(f.Quote)), ".,;:!? ")
	if i := strings.IndexAny(clause, ".,;:!?"); i >= 0 {
		clause = strings.TrimSpace(clause[:i])
	}
	if clause == "" {
		return mdInline(typ)
	}
	// Stop after the first extra rune. An exact fit needs no ellipsis.
	var buf [maxTitleRunes]rune
	n := 0
	for _, part := range [...]string{typ, ": ", clause} {
		for _, r := range part {
			if n == len(buf) {
				return mdInline(strings.TrimRightFunc(string(buf[:n-1]), unicode.IsSpace) + "…")
			}
			buf[n] = r
			n++
		}
	}
	return mdInline(string(buf[:n]))
}

// anchorLine renders the finding's selector and route as code spans for the
// header line; eligibility at ingest guarantees at least one, but the render
// reads a file that may have been hand-edited, so an absent anchor falls back to
// a placeholder rather than a blank.
func anchorLine(f analyze.Finding) string {
	var parts []string
	if f.UI != nil {
		if !session.CodeRendersEmpty(f.UI.Selector) {
			parts = append(parts, mdCode(f.UI.Selector))
		}
		if !session.CodeRendersEmpty(f.UI.Route) {
			parts = append(parts, mdCode(f.UI.Route))
		}
	}
	if len(parts) == 0 {
		return "—"
	}
	return strings.Join(parts, " on ")
}

// writeSteps derives the reproduction steps from the finding's event window: one
// orientation line from the first event's route, then one imperative line per
// event at or before the finding's t, naming the selector where the event
// carries one. Utterances are not steps; they are what the quote already
// carries. A window with no such event yields a single line saying so, rather
// than an empty list under a heading that promises steps.
func writeSteps(out *session.ModelDocument, window []timeline.Entry, descriptions map[*timeline.Entry]string) {
	n := 0
	write := func(step string) {
		n++
		out.WriteString(strconv.Itoa(n))
		out.WriteString(". ")
		out.WriteString(step)
		out.WriteByte('\n')
	}
	for i := range window {
		if out.Err() != nil {
			return
		}
		e := &window[i]
		if e.Src != "event" {
			continue
		}
		if n == 0 {
			route := payloadString(*e, "route")
			if !session.CodeRendersEmpty(route) {
				write("Open " + mdCode(route) + ".")
			}
		}
		// Windows share entries, even without event IDs. Retain at most
		// 1 MiB of short descriptions and never cache a large paste.
		step, ok := descriptions[e]
		if !ok {
			step = describeEvent(*e)
			if descriptions != nil && len(descriptions) < 1024 && len(step) <= 1024 {
				descriptions[e] = step
			}
		}
		write(step)
	}
	if n == 0 {
		write("(no interaction event precedes the finding in its event window)")
	}
}

// describeEvent turns one interaction event into an imperative step. Every
// value comes from an attacker-authorable timeline, so each goes through the
// shared escape set: selectors and values in code spans, text inline.
func describeEvent(e timeline.Entry) string {
	kind := strings.TrimSpace(session.SafeText(payloadString(e, "kind")))
	selector := payloadString(e, "selector")
	text := e.DisplayText()
	value := payloadString(e, "value")
	target := ""
	switch {
	case !session.CodeRendersEmpty(selector):
		target = mdCode(selector)
	case strings.TrimSpace(session.SafeText(text)) != "":
		target = "“" + mdInline(text) + "”"
	}
	switch kind {
	case "click":
		if target == "" {
			return "Click."
		}
		return "Click " + target + "."
	case "input":
		if session.CodeRendersEmpty(value) {
			if target == "" {
				return "Edit the field."
			}
			return "Edit " + target + "."
		}
		if target == "" {
			return "Enter " + mdCode(value) + "."
		}
		return "Enter " + mdCode(value) + " in " + target + "."
	case "":
		kind = "interact with"
	}
	// Capitalise the first rune, not the first byte: kind is attacker-authorable
	// and a multi-byte first character sliced at kind[:1] would put invalid UTF-8
	// into the rendered draft after every sanitiser has run. The verb then goes
	// through the inline escape like every other value, so a kind of
	// `![x](http://h/b.png)` cannot become a live image in the pasted issue.
	first, size := utf8.DecodeRuneInString(kind)
	verb := mdInline(string(unicode.ToUpper(first)) + kind[size:])
	if target == "" {
		return verb + "."
	}
	return verb + " " + target + "."
}

func payloadString(e timeline.Entry, key string) string {
	if s, ok := e.Payload[key].(string); ok {
		return s
	}
	return ""
}

// mdInline neutralises the inline Markdown an attacker-authored record could
// otherwise smuggle into the rendered draft; the escape set lives in
// session.SafeInline, shared with every Markdown artefact.
func mdInline(s string) string { return session.SafeInline(s) }

// mdCode renders untrusted text inside a Markdown code span, where backslash
// escapes do not apply: backticks are stripped so the span cannot be closed
// early. This is report.mdCode's rule, applied for the same reason.
func mdCode(s string) string {
	return "`" + strings.ReplaceAll(session.SafeText(s), "`", "") + "`"
}

func codeOrNone(s string) string {
	if session.CodeRendersEmpty(s) {
		return "`(none)`"
	}
	return mdCode(s)
}

func mdOrNone(s string) string { return mdOrPlaceholder(s, "(none)") }

func mdOrDash(s string) string { return mdOrPlaceholder(s, "—") }

// mdOrPlaceholder decides presence on the rendered form, not the raw one.
func mdOrPlaceholder(s, placeholder string) string {
	if strings.TrimSpace(session.SafeText(s)) == "" {
		return placeholder
	}
	return mdInline(s)
}
