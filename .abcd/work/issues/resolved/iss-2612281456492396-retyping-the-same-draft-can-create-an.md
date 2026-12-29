---
schema_version: 1
id: "iss-2612281456492396"
slug: "retyping-the-same-draft-can-create-an"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/drafttests/review_test.go"
remedy: "Treat a validated, unchanged edit as acceptance."
resolution: "Treat a validated, unchanged edit as acceptance. Covered by `TestInteractiveRetypedDraftRecordsAccepted`."
impact: fix
related_intents: [itd-2612281445295177]
---

Retyping the same draft can create an empty edit.
