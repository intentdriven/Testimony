---
id: itd-2612281445293471
slug: speech-clicks-and-terminal-output-follow
spec_id: spc-2612281448055451
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2, itd-9, itd-3, itd-11]
severity: minor
impact: fix
origin: researcher-authored
production_mode: hand-written
related_issues: [iss-2612281452301734, iss-2612281452305703, iss-2612281452306531, iss-2612281456459042, iss-2612281456475327, iss-2612281456500532, iss-2609120446227442]
---

# Keep speech and events aligned from capture to issue drafts

## Press Release

> Speech, clicks and terminal output follow one session clock through the report, test plan and issue drafts. “I can find the same event at the edge of a quote in each view,” says Alice.

## Why This Matters

Dropping a click on a window boundary changes which interaction supports a finding. A missing word timestamp must never invent an event at the start of a session.

## Mechanism

Use exact microsecond bounds where representable and preserve finer values otherwise. Cross-check the same fractional offsets and inclusive endpoints in every evidence view.

## Scope Conditions

- The manifest supplies the origin, transcript times are session-relative and the event clock is expressed in epoch milliseconds. Inputs may include sub-millisecond offsets. <!-- cond: cond-2612281448056459 -->

## Acceptance Criteria

- **Given** a fractional recording offset or an early cast, **when** Alice imports and merges it, **then** the sign and supported precision survive until the specified rounding step.
- **Given** an event exactly on either endpoint of a window, **when** Alice renders the report, test or mapping request, **then** the event is eligible and an event just outside is excluded.
- **Given** a word with missing time and a word at time zero, **when** Alice merges the speech, **then** only the timed word appears in the alignment and the utterance remains.
- **Given** a timestamp just below a display boundary, **when** Alice views it through reporting and review, **then** the signed clock agrees across views.

## Planning basis

This is a retrospective plan for the local work based on `d48237e`. Its criteria describe observable outcomes. The comparison records the evidence and its limits separately.

## Decisions

Keep this intent separate from itd-2. A reviewable finding needs accurate evidence, while the same clock also serves reports without findings.

## Audit Notes

The fidelity review follows comparison with the working tree.

<!-- abcd-review: INGESTED receipt=rcp-c83bdca01906 -->
Fidelity review — receipt rcp-c83bdca01906 (verifier intent-auditor gpt-6).

Provenance: intent-auditor@gpt-6 · rubric_hash sha256:b81f033fe3ed82e2df7be84d53db417ca891ebc280b11f85a53501dfdc4007c2 · prompt_hash sha256:1b80098ad6f54d0eb86f34a9c3f5ca1efb32ccf0b567385e2d7f246f83db9a92
Input attestations: diff:d48237e to local worktree, binary git diffs per cited path in sorted order including untracked files@sha256:38dc1ce8eedeead7a8d14752847463963900975aea315d8de7362757feacd5a8; snapshot:Local working files cited in this review, each once in sorted path order@sha256:8d4e3dcf8d2e4c2f88d307055969aee6d061fa0cb94ad83eb947c4529c1f2e57;

Acceptance rollup: MET 4 · MET_WITH_CONCERNS 0 · NOT_MET 0 · INCONCLUSIVE 0

Per-criterion verdicts:
- ac-1 — MET: The metadata probe subtracts the session origin before scaling. A 5.45 ms offset survives in the sidecar. The cast fixture checks that a negative half millisecond tie rounds away from zero.
  evidence: internal/transcribe/transcribe_test.go:1180 — "{"20.007450", 0.00545, 1.01, 2.01}"
  evidence: internal/cast/cast_test.go:565 — "wantMS: -501"
- ac-2 — MET: The report and both request builders use the same bounds. The report includes events up to and including the upper bound. The requests use the first event strictly beyond that bound as the end of the slice. Each takes the lower endpoint inclusively.
  evidence: internal/report/report.go:104 — "events[next].T <= hi"
  evidence: internal/drafttests/window.go:79 — "return entries[i].T > end"
- ac-3 — MET: Merge checks for a supplied time before retaining a word. The mixed fixture preserves the utterance and a word at zero while omitting missing and null alignments.
  evidence: internal/timeline/timeline.go:543 — "if raw.T != nil {"
  evidence: internal/timeline/timeline_test.go:460 — "want := []Word{{"I", -0.5}, {"clicked", 0}, {"happened", 1.5}}"
- ac-4 — MET: Reporting and review share a clock that rounds before assigning the sign. The representable values immediately below half a second in magnitude display as zero in both views.
  evidence: internal/session/clock.go:18 — "seconds := int64(math.Round(sec))"
  evidence: .abcd/development/research/2026-12-27-first-run-review.md:42 — "The nearest representable value below 0.5 renders as `00:00`"

Gap audit:
- honoured:
  - Both consumers use the shared window calculation. The report gives each event to the first matching utterance. Requests can include an event in several findings.
    evidence: internal/report/report.go:99 — "timeline.WindowBounds(u.T, timeline.SpeechEnd(u), window)"
    evidence: internal/drafttests/window.go:77 — "timeline.WindowBounds(bounds.lo, bounds.hi, window)"
  - Mapping uses the drafting window implementation. The decimal fixture excludes the nearby event outside the lower bound.
    evidence: internal/coderefs/emit.go:146 — "drafttests.Windows(entries, mappable, window)"
    evidence: internal/drafttests/window_test.go:67 — "{T: 0.2999999, Src: "event", ID: "outside"}"
  - The report and the human review both call the signed clock for finding times.
    evidence: internal/report/report.go:176 — "session.Clock(f.T)"
    evidence: internal/review/review.go:478 — "session.Clock(f.T)"
- diverged: (none)
- missing: (none)

Scope-condition dispositions:
- cond-2612281448056459 — survived: The recording offset uses the manifest origin in milliseconds. Merge converts interaction times to seconds relative to that origin. Speech already uses the session clock and fractional offsets enter before display rounding.
  evidence: internal/transcribe/ffmpeg.go:218 — "delta := created.Sub(time.UnixMilli(t0EpochMS))"
  evidence: internal/timeline/timeline.go:175 — "float64(rec.T-t0EpochMS) / 1000.0"
<!-- abcd-review-end receipt=rcp-c83bdca01906 -->

## Grounds

- pursued: One shift and one set of bounds should suffice for every view. A boundary event lost only in one output or a false zero-time word would refute this.
