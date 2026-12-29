---
schema_version: 1
id: "iss-2612281452168396"
slug: "merge-builds-a-second-id-index"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 14"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/performance_test.go"
remedy: "Check event IDs against the transcript index."
resolution: "The recorded comparison measures 12,475,612 → 11,601,060 B per 8,192 events. Evidence from `BenchmarkMergeEventIDs`."
impact: fix
related_intents: [itd-2612281445307644]
---

Merge builds a second ID index.
