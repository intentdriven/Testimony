---
schema_version: 1
id: "iss-2612281452239732"
slug: "ordinary-text-incurs-unicode-lookup"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 33"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/session/performance_test.go"
remedy: "Use a printable ASCII check, preserve permitted newlines in place and start escaping only at the first trigger."
resolution: "The recorded comparison measures 2,241 → 173 ns per plain sample, 640 → 0 B inline and 992 → 0 B multiline. Evidence from `BenchmarkSessionText`, `TestPlainTextDoesNotNeedScratchStorage`."
impact: fix
related_intents: [itd-2612281445307644]
---

Ordinary text incurs Unicode lookup, inline copies and a split and join for diagnostics.
