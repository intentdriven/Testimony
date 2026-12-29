---
schema_version: 1
id: "iss-2612281452247795"
slug: "jsonl-measurement-and-writing-each-copy"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 35"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/session/performance_test.go"
remedy: "Count encoder bytes directly and forward only in-budget data to the staged output."
resolution: "The recorded comparison measures 335,953 → 48 B to measure and 342,238 → 6,305 B to write 320 KiB. Evidence from `BenchmarkSessionIO/Measure`, `BenchmarkSessionIO/Write`."
impact: fix
related_intents: [itd-2612281445307644]
---

JSONL measurement and writing each copy a whole encoded record.
