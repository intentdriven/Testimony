---
schema_version: 1
id: "iss-2612281452231527"
slug: "ingest-serialises-every-accepted-record"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 31"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/analyze/performance_test.go"
remedy: "All three commands commit the exact checked bytes, with error labels generated only on failure."
resolution: "The recorded comparison measures 1,000 → 500 finding encodes. Evidence from `BenchmarkIngestFindings`."
impact: fix
related_intents: [itd-2612281445307644]
---

Ingest serialises every accepted record twice.
