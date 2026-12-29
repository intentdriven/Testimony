---
schema_version: 1
id: "iss-2612281452202182"
slug: "a-five-line-source-preview-loads-and"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 23"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/coderefs/performance_test.go"
remedy: "Check the descriptor size and scan only through the requested context."
resolution: "The recorded comparison measures 4,005,632 → 10,024 B. Evidence from `BenchmarkSnippet`."
impact: fix
related_intents: [itd-2612281445307644]
---

A five-line source preview loads and splits a 1 MB file.
