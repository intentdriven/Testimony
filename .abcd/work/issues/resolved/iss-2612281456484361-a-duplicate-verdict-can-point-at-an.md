---
schema_version: 1
id: "iss-2612281456484361"
slug: "a-duplicate-verdict-can-point-at-an"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/review/review_test.go"
remedy: "Compare the displayed source and target against the current records under the append lock."
resolution: "Compare the displayed source and target against the current records under the append lock. Covered by `TestDuplicateRefusesReusedTargetID`."
impact: fix
related_intents: [itd-2612281445295177]
---

A duplicate verdict can point at an unseen replacement finding with the same ID.
