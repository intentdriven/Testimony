---
schema_version: 1
id: "iss-2612281649445677"
slug: "checking-the-merged-size-of-2-048"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/size.go"
remedy: "Measure a batch with one counting writer, reusable row and encoder."
resolution: "TestCheckSizeSharesEncoder verifies the allocation reduction with both JSON decoders and the race detector. The ID width and exact line boundary tests pass."
impact: fix
resolved_by:
  intent: "itd-2612281445307644"
  spec: "spc-2612281448064313"
---

Checking the merged size of 2,048 interactions uses the same 6,144 allocations as creating a new encoder for every row.
