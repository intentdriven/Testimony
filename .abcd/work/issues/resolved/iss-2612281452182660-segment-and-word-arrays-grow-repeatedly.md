---
schema_version: 1
id: "iss-2612281452182660"
slug: "segment-and-word-arrays-grow-repeatedly"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 19"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/performance_test.go"
remedy: "Reserve segment space and allocate word storage on the first accepted word."
resolution: "The recorded comparison measures 1,958,870 → 808,746 B per 1,000 segments of 29 words. Evidence from `BenchmarkMapSegments`, `TestAlignedWordStorage`."
impact: fix
related_intents: [itd-2612281445307644]
---

Segment and word arrays grow repeatedly despite known lengths.
