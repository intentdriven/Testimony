---
schema_version: 1
id: "iss-2612281452204231"
slug: "counting-source-lines-allocates-two"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 24"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/coderefs/performance_test.go"
remedy: "Read bounded chunks directly into one stack buffer."
resolution: "The recorded comparison measures 70,096 → 440 B for 2 KB. Evidence from `BenchmarkCountSourceLines`."
impact: fix
related_intents: [itd-2612281445307644]
---

Counting source lines allocates two buffers.
