---
schema_version: 1
id: "iss-2612281452141755"
slug: "accumulating-a-long-terminal-line"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 7"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cast/capture_perf_test.go"
remedy: "Reserve space when the line fits even at maximum JSON expansion."
resolution: "The recorded comparison measures 1,542,164 → 296,177 B for 288 KiB. Evidence from `BenchmarkCastLongLine`."
impact: fix
related_intents: [itd-2612281445307644]
---

Accumulating a long terminal line repeatedly copies its prefix.
