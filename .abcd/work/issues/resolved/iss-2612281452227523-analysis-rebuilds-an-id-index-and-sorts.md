---
schema_version: 1
id: "iss-2612281452227523"
slug: "analysis-rebuilds-an-id-index-and-sorts"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 29"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/analyze/performance_test.go"
remedy: "Reuse validated file positions."
resolution: "The recorded comparison measures 5,384,384 → 4,514,205 B for 4,096 entries. Evidence from `BenchmarkTimelineForIngest`."
impact: fix
related_intents: [itd-2612281445307644]
---

Analysis rebuilds an ID index and sorts for order-independent checks.
