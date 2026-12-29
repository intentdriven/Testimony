---
schema_version: 1
id: "iss-2612281513020385"
slug: "consumers-sort-exchanged-timelines"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "First-run performance review, 27 December 2026, additional measurements"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/performance_test.go"
remedy: "Detect the first inversion and reserve a stable sort for disordered input."
resolution: "TestSortByTimeKeepsTiesAndReusesOrderedInput and BenchmarkSortMergedTimeline cover equal times and 60,000 ordered entries."
impact: fix
related_intents: [itd-2612281445307644]
---

Consumers sort exchanged timelines already in chronological order.
