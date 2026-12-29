---
schema_version: 1
id: "iss-2612281452162116"
slug: "ordered-inputs-incur-a-complete-stable"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 13"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/performance_test.go"
remedy: "Interleave ordered streams with speech first on ties and retain sorting for unordered input."
resolution: "The recorded comparison measures 1.574 → 1.221 ms per 8,192 entries. Evidence from `BenchmarkBuildEntriesOrdered`, `TestBuildEntriesInterleavesStableTies`."
impact: fix
related_intents: [itd-2612281445307644]
---

Ordered inputs incur a complete stable sort.
