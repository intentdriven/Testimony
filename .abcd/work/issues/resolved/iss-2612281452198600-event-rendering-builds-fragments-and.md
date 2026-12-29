---
schema_version: 1
id: "iss-2612281452198600"
slug: "event-rendering-builds-fragments-and"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 21"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/report/performance_test.go"
remedy: "Append fields directly to the report."
resolution: "The recorded comparison measures 10,333,110 → 8,153,059 B per 256 events with 4,000-byte values. Evidence from `BenchmarkReportEventFields`."
impact: fix
related_intents: [itd-2612281445307644]
---

Event rendering builds fragments and copies joined lines.
