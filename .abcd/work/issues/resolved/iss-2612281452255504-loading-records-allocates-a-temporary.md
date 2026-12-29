---
schema_version: 1
id: "iss-2612281452255504"
slug: "loading-records-allocates-a-temporary"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 36"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/session/performance_test.go"
remedy: "Decode into the result, bound growth and size scanner buffers to the workload."
resolution: "The recorded comparison measures 4,612,569 → 2,761,173 B per 8,192 rows, 66,016 → 4,576 B for a short decision check. Evidence from `BenchmarkSessionIO/Read`, `BenchmarkSessionIO/ShortFile`, `TestReadJSONLSkewedRecordSizes`."
impact: fix
related_intents: [itd-2612281445307644]
---

Loading records allocates a temporary object per row and repeatedly grows the result.
