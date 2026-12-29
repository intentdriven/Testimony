---
schema_version: 1
id: "iss-2612281512595509"
slug: "writing-a-large-jsonl-collection-copies"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "First-run performance review, 27 December 2026, additional measurements"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/session/performance_test.go"
remedy: "Encode each typed element by address while keeping one JSON line per item."
resolution: "TestWriteJSONLDoesNotCopyEveryRow and BenchmarkSessionIO/WriteMany cover 8,192 rows. The first-run review records a change from 8,217 allocations to 24."
impact: fix
related_intents: [itd-2612281445307644]
---

Writing a large JSONL collection copies every record into an interface.
