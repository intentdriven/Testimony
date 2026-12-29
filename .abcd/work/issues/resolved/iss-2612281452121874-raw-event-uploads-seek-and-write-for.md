---
schema_version: 1
id: "iss-2612281452121874"
slug: "raw-event-uploads-seek-and-write-for"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 2"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/demo/capture_perf_test.go"
remedy: "One append covers a validated batch and preserves complete lines on a short write."
resolution: "The recorded comparison measures 512 seeks and writes → 1 of each. Evidence from `TestBatchAppendsOnce`."
impact: fix
related_intents: [itd-2612281445280911]
---

Raw event uploads seek and write for each row.
