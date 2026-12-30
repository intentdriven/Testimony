---
schema_version: 1
id: "iss-2612281452136232"
slug: "sizing-repeats-for-each-output-line-at"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 6"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cast/capture_perf_test.go"
remedy: "Reuse the envelope budget until the timestamp changes."
resolution: "The recorded comparison measures 78,514 → 785 B per 100 lines. Evidence from `BenchmarkCastLineBudgets`, `TestCastBudgetRefreshesWithFrameTime`."
impact: fix
related_intents: [itd-2612281445307644]
---

Sizing repeats for each output line at one timestamp.
