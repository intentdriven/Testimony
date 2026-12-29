---
schema_version: 1
id: "iss-2612281530447362"
slug: "rejecting-a-mislinked-test-blocks-the"
severity: "major"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 1 of .abcd/work/reviews/2026-12-28-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/07-review.md:95"
remedy: "none (filed automatically)"
finding_ref: cfk-c992717ed895f773
related_intents: [itd-2612281445295177]
resolution: "The review and schema guidance distinguishes corrections from replacements. The CLI rehearsal refuses both overwrites, then creates and renders corrected tests and references in fresh working copies with the same manifest, timeline and findings. The original files remain unchanged."
impact: internal
resolved_by:
  intent: "itd-2612281445295177"
  spec: "spc-2612281448053288"
---

Rejecting a mislinked test blocks the prescribed replacement.

A sequencing impossibility (severity major) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/04-surfaces/07-review.md:95` — "way to change the link is to reject the draft and ingest a new one."
- End B: `.abcd/development/brief/04-surfaces/08-draft-tests.md:132` — "ingest refuses to overwrite a `tests.jsonl` that already holds decision records."

Rejection appends a decision. The next ingest then refuses to replace tests.jsonl, so the reviewer cannot follow the correction instructions in that session. State this limit in the review and schema pages and describe only a recovery route that preserves the decision history.

Evidence: `.abcd/work/reviews/2026-12-28-consistency/00-summary.md`, finding 1.
