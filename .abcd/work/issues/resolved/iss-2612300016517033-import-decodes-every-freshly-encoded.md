---
schema_version: 1
id: "iss-2612300016517033"
slug: "import-decodes-every-freshly-encoded"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cast/write.go"
remedy: "Share timing and kind validation with the JSON decoder, keep exact encoded size checks, and avoid decoding the output again."
resolution: "The writer validates typed events and measures actual encoded bytes. The 256-event rewrite benchmark falls from 2593 to 543 allocations with timestamp and size checks intact."
impact: fix
---

Import decodes every freshly encoded terminal row to validate data that is already available as a typed interaction.
