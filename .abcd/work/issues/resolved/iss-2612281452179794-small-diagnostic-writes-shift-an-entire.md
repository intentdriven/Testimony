---
schema_version: 1
id: "iss-2612281452179794"
slug: "small-diagnostic-writes-shift-an-entire"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 15"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/tail/buffer_test.go"
remedy: "A shared circular buffer keeps the latest 8 KiB."
resolution: "The recorded comparison measures 301.828 → 8.031 µs per 4,096 writes. Evidence from `BenchmarkDiagnosticLines`, `TestIncrementalWrites`."
impact: fix
related_intents: [itd-2612281445307644]
---

Small diagnostic writes shift an entire retained window.
