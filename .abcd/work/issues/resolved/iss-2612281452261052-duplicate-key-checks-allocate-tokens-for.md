---
schema_version: 1
id: "iss-2612281452261052"
slug: "duplicate-key-checks-allocate-tokens-for"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 39"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/session/performance_test.go"
remedy: "Inspect nested objects while consuming scalar lists as a unit."
resolution: "The recorded comparison measures 81 → 44 allocations for a five-step draft. Evidence from `BenchmarkSessionIO/RecordKeys`, `TestAnswerKeyCheckIncludesObjectsInArrays`."
impact: fix
related_intents: [itd-2612281445307644]
---

Duplicate-key checks allocate tokens for every scalar in a list.
