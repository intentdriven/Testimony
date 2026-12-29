---
schema_version: 1
id: "iss-2612281452301734"
slug: "a-5-45-ms-offset-becomes-roughly-5-ms-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability review, 27 December 2026, item 9"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/transcribe_test.go"
remedy: "Subtract in source units and round ties consistently when converting to the session clock."
resolution: "Offset calculation subtracts timestamps before converting to seconds. The transcript rounds decimal ties consistently. Checked by `TestDerivedOffsetRetainsFractionalSeconds`, `TestMapSegmentsRoundsDecimalTies`."
impact: fix
related_intents: [itd-2612281445293471]
---

A 5.45 ms offset becomes roughly 5 ms. A 1.005 s speech timestamp rounds down to 1.00 s.
