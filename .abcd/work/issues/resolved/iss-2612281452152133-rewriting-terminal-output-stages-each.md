---
schema_version: 1
id: "iss-2612281452152133"
slug: "rewriting-terminal-output-stages-each"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 9"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cast/capture_perf_test.go"
remedy: "Encode into the replacement buffer and check each appended span."
resolution: "The recorded comparison measures 1,072,590 → 912,404 B per 256 records. Evidence from `BenchmarkCastRewrite`."
impact: fix
related_intents: [itd-2612281445307644]
---

Rewriting terminal output stages each encoded row in its own buffer.
