---
schema_version: 1
id: "iss-2612281452199767"
slug: "speech-rendering-formats-the-same-field"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 22"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/report/performance_test.go"
remedy: "Check the rendered result once."
resolution: "The recorded comparison measures 12,288 → 8,192 B. Evidence from `BenchmarkReportSpeechText`, `TestSpeechRenderingSinglePass`."
impact: fix
related_intents: [itd-2612281445307644]
---

Speech rendering formats the same field for both visibility and display.
