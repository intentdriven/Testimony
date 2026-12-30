---
schema_version: 1
id: "iss-2612300016517341"
slug: "a-re-import-decodes-each-retained"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cast/write.go"
remedy: "Read ordinary rows once, retain the short probe for long terminal output, and preserve escaped or malformed record behavior."
resolution: "The reimport tests cover mixed, malformed and escaped rows. A 2048-row mixed reimport uses 4.22 MB against 6.98 MB, with 32829 allocations against 61503."
impact: fix
---

A re-import decodes each retained browser interaction twice, once as a kind probe and again to size the record.
