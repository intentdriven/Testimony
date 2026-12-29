---
schema_version: 1
id: "iss-2612281452156023"
slug: "sizing-one-entry-invokes-a-complete"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 10"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/performance_test.go"
remedy: "Use the speech and event constructors directly."
resolution: "The recorded comparison measures 14 → 9 allocations per pair. Evidence from `BenchmarkSingleEntries`."
impact: fix
related_intents: [itd-2612281445307644]
---

Sizing one entry invokes a complete merge.
