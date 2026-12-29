---
schema_version: 1
id: "iss-2612281559045700"
slug: "guided-review-accepts-a-partial-final-y"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Guided review acceptance checks, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/session/prompt.go"
remedy: "Require a complete line in guided review. Preserve ordinary review's explicit final-answer handling."
resolution: "A guided answer requires Enter. TestGuidedReviewDelegatesWithoutImplicitSaves covers incomplete y and yes in all three queues. In a terminal the finding file remains identical on end of input. TestReviewDistinguishesEOFAndReadFailure preserves ordinary review."
impact: fix
resolved_by:
  intent: "itd-2612281446385526"
  spec: "spc-2612281448085519"
---

Guided review accepts a partial final y at end of input as permission to save. In a terminal a finding is recorded after the input ends without submitting the confirmation line.
