---
schema_version: 1
id: "iss-2612281559049016"
slug: "backing-out-of-a-guided-draft-edit"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Guided review acceptance checks, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/drafttests/review.go"
remedy: "Redisplay the original draft after a cancelled preview before prompting for another decision."
resolution: "Guided Back redraws the original draft before the next choice. TestGuidedDraftBackRestoresOriginal and a terminal trial confirm that accepting then records the original without an edit."
impact: fix
resolved_by:
  intent: "itd-2612281446385526"
  spec: "spc-2612281448085519"
---

Backing out of a guided draft edit leaves the rejected preview as the last visible draft. Accepting at that point records the original draft without showing it again.
