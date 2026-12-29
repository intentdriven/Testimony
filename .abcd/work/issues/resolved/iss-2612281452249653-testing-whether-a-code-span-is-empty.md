---
schema_version: 1
id: "iss-2612281452249653"
slug: "testing-whether-a-code-span-is-empty"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 34"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/session/performance_test.go"
remedy: "Stop at the first visible rune."
resolution: "The recorded comparison measures 48 → 0 B per field. Evidence from `BenchmarkSessionText/Presence`."
impact: fix
related_intents: [itd-2612281445307644]
---

Testing whether a code span is empty builds the entire displayed string.
