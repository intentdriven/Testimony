---
schema_version: 1
id: "iss-2612281452257478"
slug: "the-answer-decoder-buffers-a-complete"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 38"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/session/performance_test.go"
remedy: "Decode records individually and consume metadata without retaining it."
resolution: "The recorded comparison measures 392,704 → 265,736 B for 1,024 records, 2,086,648 → 1,750,752 B for long metadata. Evidence from `BenchmarkSessionIO/ReadAnswer`, `BenchmarkSessionIO/Metadata`."
impact: fix
related_intents: [itd-2612281445307644]
---

The answer decoder buffers a complete nested array and copies unused metadata.
