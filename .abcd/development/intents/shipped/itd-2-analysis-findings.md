---
id: itd-2
impact: additive
shipped_in: v0.2.0
slug: analysis-findings
spec_id: spc-2
severity: major
kind: standalone
---

# From Timeline to Findings, With a Human Holding the Verdict

## Press Release

> **Testimony turns a merged session timeline into structured findings.** An analysis pass reads `timeline.jsonl` and codes it under a fixed, versioned rubric, producing `findings.jsonl` — each finding typed as `bug | friction | inconsistency | preference | idea`, anchored to a timestamp, quoting the participant's own words, and citing its evidence utterances and events. Every AI-generated finding is born `status: unverified`; a verification pass lets a human flip each one to `confirmed | rejected | duplicate`, and the verdicts are retained so precision can be tracked over time.
>
> "The transcription and first-pass coding used to be the week of work that meant I only ever analysed one session in five," said Alice, usability researcher. "Now the machine does the first pass overnight, and my job is the judgement call — which is the part I actually wanted to keep."

## Why This Matters

The literature on LLM analysis of think-aloud data is consistent: machines are effective first-pass coders that both miss and occasionally invent problems. The economic win is real — transcription and coding were historically the expensive part — but only if the human retains final judgement. Building unverified-by-default into the data model, rather than into a workflow document, makes the second-coder stance structural: no finding can be mistaken for a confirmed one, and the accumulated verdicts become an ongoing measure of the analyser's precision.

## What's In Scope

- The analysis pass over `timeline.jsonl`: segment-level coding then session-level synthesis (deduplication, severity, cross-task patterns), under a versioned rubric.
- The findings schema: id, timestamp, type (`bug | friction | inconsistency | preference | idea`), severity, mode, participant quote, evidence references (utterance and event IDs), UI anchor, `status`.
- `status: unverified` as the birth state of every machine-generated finding.
- A human verification pass (report-driven or simple TUI) recording `confirmed | rejected | duplicate` verdicts, retained in `findings.jsonl`.
- On-demand keyframe requests when the transcript alone is ambiguous ("this thing here").

## What's Out of Scope

- Mapping findings to source code and drafting issues (itd-3).
- Mode B preference-elicitation rubric and the pattern library (itd-4).
- Any claim of statistical significance; findings are qualitative signals.
- Automated re-analysis or self-tuning of the rubric from verdict history.
- Keyframe *extraction* (`ffmpeg -ss` at an utterance timestamp): needs local video and a multimodal pass, tied to Mode B/mapping, and deferred pending maintainer confirmation (spc-2, flagged divergence). This slice covers the on-demand *request* only.
- Task-boundary chunking: `timeline.jsonl` carries no task markers and the manifest's task list carries no timestamps, so the analysis pass emits the whole timeline as one chunk, deferring real per-task chunking behind a seam (spc-2, flagged divergence).

## Acceptance Criteria

- **Given** a session with a merged `timeline.jsonl`, **when** the analysis pass runs, **then** `findings.jsonl` exists and every finding carries a type from the five-value set, a timestamp, a participant quote, evidence references, and `status: unverified`.
- **Given** an unverified finding, **when** Alice records a verdict in the verification pass, **then** the finding's status becomes `confirmed`, `rejected`, or `duplicate` and the verdict persists in the session artefacts.
- **Given** an ambiguous utterance, **when** the analysis pass runs, **then** the emitted request lets the model flag the verbal-only referent, at the request level (frame *extraction* is deferred; see What's Out of Scope).

## Audit Notes

<!-- abcd-review: INGESTED receipt=rcp-28175a78ed88 -->
Fidelity review — receipt rcp-28175a78ed88 (verifier intent-auditor gpt-6).

Provenance: intent-auditor@gpt-6 · rubric_hash sha256:b81f033fe3ed82e2df7be84d53db417ca891ebc280b11f85a53501dfdc4007c2 · prompt_hash sha256:029521b715e65be34561c8a3b11be6e575e600fcacd03855b4acc95effb9ffa4
Input attestations: diff:4fcd0ce..907bf5b@sha256:b6aff27ba34ba1d7e8867410005f7e35b2789b2faeb2ce73930dc9a8b56b9e8b; snapshot:d48237e with local changes, cited files concatenated in sorted path order@sha256:208f803b7e80db50f5abeb442e099bd534d0527866bf56b71ff051edf187b8d2;

Acceptance rollup: MET 1 · MET_WITH_CONCERNS 2 · NOT_MET 0 · INCONCLUSIVE 0

Per-criterion verdicts:
- ac-1 — MET_WITH_CONCERNS: A valid non-empty answer produces findings with a checked type, timestamp, evidence and matching quotation. Ingest forces each to unverified. The request allows an empty list for human review, but ingest refuses that list, so a completed analysis with no findings creates no findings file.
  evidence: internal/cli/cli.go:570 — "analyze.Ingest(sess, in, prov)"
  evidence: internal/analyze/ingest.go:112 — "readTimeline(dir)"
  evidence: internal/analyze/ingest.go:270 — "if rf.T == nil {"
  evidence: internal/analyze/validate.go:147 — "if f.T < lo || f.T > idx.end {"
  evidence: internal/analyze/validate.go:151 — "bug|friction|inconsistency|preference|idea"
  evidence: internal/analyze/validate.go:177 — "evidence id %q not found in the timeline"
  evidence: internal/analyze/validate.go:184 — "strings.Contains(idx.uttText[pos], quote)"
  evidence: internal/analyze/ingest.go:156 — "findings[i].Status = "unverified""
  evidence: internal/analyze/ingest.go:169 — "commitFindings(dir, records, newOnly)"
  evidence: internal/analyze/analyze_test.go:152 — "got[0].Status != "unverified""
  evidence: internal/analyze/emit.go:150 — "return an empty list for the human reviewer."
  evidence: internal/analyze/ingest.go:127 — "answer contains no findings"
- ac-2 — MET: Both the interactive walk and a direct verdict append a dated decision to findings.jsonl. The last decision sets the displayed status, including the target for a duplicate. The round-trip fixture checks that the original findings remain intact and the report reflects the decisions.
  evidence: internal/cli/cli.go:1022 — "review.Run(review.Options{"
  evidence: internal/review/review.go:195 — "AppendVerdict(opts.Dir, rec, findings)"
  evidence: internal/review/review.go:288 — "Verdict: "confirmed""
  evidence: internal/review/review.go:290 — "Verdict: "rejected""
  evidence: internal/review/review.go:310 — "Verdict: "duplicate", Of: of, At: opts.Today"
  evidence: internal/review/review.go:322 — "AppendVerdict(opts.Dir, rec, findings)"
  evidence: internal/review/review.go:389 — "filepath.Join(dir, session.FindingsFile)"
  evidence: internal/review/review.go:412 — "return session.AppendRecord(a)"
  evidence: internal/analyze/analyze.go:478 — "m[v.Finding] = Status{Value: v.Verdict, Of: of, At: v.At}"
  evidence: internal/report/report.go:151 — "analyze.EffectiveStatus(findings, verdicts)"
  evidence: internal/report/report_test.go:67 — "before != after"
  evidence: internal/report/report_test.go:83 — "duplicate of F-001"
- ac-3 — MET_WITH_CONCERNS: The emitted rubric addresses ambiguous speech explicitly. It tells the model to cite the utterance and omit an unsupported UI anchor. That signals ambiguity only indirectly, since a finding with no UI for another reason looks the same. The criterion excludes frame extraction.
  evidence: internal/cli/cli.go:577 — "analyze.EmitRequest(sess)"
  evidence: internal/analyze/emit.go:86 — "When the referent is verbal-only and ambiguous"
  evidence: internal/analyze/emit.go:86 — "still cite the utterance, and set `ui` only if an event names the element"
  evidence: internal/analyze/emit.go:81 — "Use the fields in the example with no extra fields."
  evidence: internal/analyze/ingest.go:255 — "`json:"ui,omitempty"`"
  evidence: internal/session/answer.go:126 — "dec.DisallowUnknownFields()"

Gap audit:
- honoured:
  - The versioned request asks for segment coding and session synthesis, including cross-task patterns.
    evidence: internal/analyze/analyze.go:33 — "const RubricVersion = "testimony-analysis/v1""
    evidence: internal/analyze/emit.go:51 — "Testimony analysis rubric: %s"
    evidence: internal/analyze/emit.go:61 — "Pass 1 — segment coding."
    evidence: internal/analyze/emit.go:65 — "Pass 2 — session synthesis."
    evidence: internal/analyze/emit.go:67 — "spot patterns across tasks."
  - Findings retain their original status and the history of human decisions. A fresh ingest refuses to overwrite verdicts.
    evidence: internal/analyze/ingest.go:156 — "findings[i].Status = "unverified""
    evidence: internal/review/review.go:412 — "return session.AppendRecord(a)"
    evidence: internal/analyze/ingest.go:195 — "session.HoldsRecordKind(current, path, "verdict")"
    evidence: internal/analyze/ingest.go:200 — "it already holds verdict records"
    evidence: internal/analyze/analyze_test.go:578 — "func TestEffectiveStatusLastWins("
- diverged:
  - The CLI divides analysis into a request and a separate ingest. An external analyst or model must supply the answer between those commands.
    evidence: internal/cli/cli.go:577 — "analyze.EmitRequest(sess)"
    evidence: internal/analyze/emit.go:148 — "Answer with a single JSON document"
    evidence: internal/cli/cli.go:570 — "analyze.Ingest(sess, in, prov)"
  - An answer containing zero findings remains a hand-off to the human reviewer. The CLI refuses to store it as a completed empty analysis.
    evidence: internal/analyze/emit.go:150 — "return an empty list for the human reviewer."
    evidence: internal/analyze/ingest.go:126 — "if len(raws) == 0 {"
    evidence: internal/analyze/ingest.go:127 — "answer contains no findings"
- missing:
  - The in-scope request for a keyframe has no distinct representation in the accepted finding. The spoken citation and optional UI anchor are the available signals.
    evidence: internal/analyze/emit.go:86 — "still cite the utterance"
    evidence: internal/analyze/emit.go:81 — "with no extra fields."
    evidence: internal/analyze/ingest.go:247 — "type rawFinding struct {"
    evidence: internal/analyze/ingest.go:254 — "`json:"evidence"`"
    evidence: internal/analyze/ingest.go:255 — "`json:"ui,omitempty"`"
    evidence: internal/session/answer.go:126 — "dec.DisallowUnknownFields()"
<!-- abcd-review-end receipt=rcp-28175a78ed88 -->
