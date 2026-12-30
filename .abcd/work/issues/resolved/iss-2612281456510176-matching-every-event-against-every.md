---
schema_version: 1
id: "iss-2612281456510176"
slug: "matching-every-event-against-every"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/report/report_test.go"
remedy: "Advance over ordered events while preserving first-match ownership on overlapping windows."
resolution: "Advance over ordered events while preserving first-match ownership on overlapping windows. Covered by `TestRenderOverlappingWindows`."
impact: fix
related_intents: [itd-2612281445307644]
---

Matching every event against every utterance needlessly repeats the entire search.
