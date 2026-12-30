---
schema_version: 1
id: "iss-2612300024095449"
slug: "mapping-a-line-in-a-known-oversized-file"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/coderefs/ingest.go"
remedy: "Reject a known oversize from the opened descriptor and keep the streaming limit for growth."
resolution: "The sparse 16 MiB plus one byte benchmark drops from 1.51 ms to 18 microseconds per refusal in the local sample. A CLI test rejects 16 oversized line references without changing prior decisions."
impact: fix
---

Mapping a line in a known oversized file reads an entire scan allowance before refusing it.
