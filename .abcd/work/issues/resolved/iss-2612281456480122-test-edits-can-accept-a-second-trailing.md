---
schema_version: 1
id: "iss-2612281456480122"
slug: "test-edits-can-accept-a-second-trailing"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/drafttests/review_test.go"
remedy: "Read one complete edit and reject trailing data before appending a decision."
resolution: "Read one complete edit and reject trailing data before appending a decision. Covered by `TestEditRequiresExactlyOneObject`."
impact: fix
related_intents: [itd-2612281445295177]
---

Test edits can accept a second trailing JSON object.
