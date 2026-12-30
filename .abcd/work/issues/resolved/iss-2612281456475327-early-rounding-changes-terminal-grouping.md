---
schema_version: 1
id: "iss-2612281456475327"
slug: "early-rounding-changes-terminal-grouping"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cast/coalesce_test.go"
remedy: "Compare precise event times before quantising offsets and timestamps for storage."
resolution: "Compare precise event times before quantising offsets and timestamps for storage. Covered by `TestCoalescerBoundaries`, `TestCoalescerAppliesTheOffset`."
impact: fix
related_intents: [itd-2612281445293471]
---

Early rounding changes terminal grouping immediately before quarter-second and one-second cut-offs.
