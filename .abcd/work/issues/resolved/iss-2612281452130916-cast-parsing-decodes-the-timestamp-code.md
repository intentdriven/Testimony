---
schema_version: 1
id: "iss-2612281452130916"
slug: "cast-parsing-decodes-the-timestamp-code"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 5"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cast/capture_perf_test.go"
remedy: "Decode into a typed tuple in one pass and check its arity."
resolution: "The recorded comparison measures 944 → 344 B per tuple. Evidence from `BenchmarkCastParseOutput`."
impact: fix
related_intents: [itd-2612281445307644]
---

Cast parsing decodes the timestamp, code and text separately.
