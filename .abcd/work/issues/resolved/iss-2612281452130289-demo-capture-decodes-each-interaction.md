---
schema_version: 1
id: "iss-2612281452130289"
slug: "demo-capture-decodes-each-interaction"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 4"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/demo/capture_perf_test.go"
remedy: "Both operations use the same decoded record."
resolution: "The recorded comparison measures 36,390 → 31,941 B for a 4 KiB interaction. Evidence from `BenchmarkDemoInteraction`."
impact: fix
related_intents: [itd-2612281445280911]
---

Demo capture decodes each interaction separately for validation and sizing.
