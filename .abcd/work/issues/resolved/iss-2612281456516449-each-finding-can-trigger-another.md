---
schema_version: 1
id: "iss-2612281456516449"
slug: "each-finding-can-trigger-another"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/drafttests/drafttests_test.go"
remedy: "Use bounded event lookups and preserve input order and equal times."
resolution: "Use bounded event lookups and preserve input order and equal times. Covered by `TestWindowsRetainFindingOrderAndTimeTies`, `TestWindowsIncludesDecimalEndpoints`."
impact: fix
related_intents: [itd-2612281445307644]
---

Each finding can trigger another complete scan of the merged timeline.
