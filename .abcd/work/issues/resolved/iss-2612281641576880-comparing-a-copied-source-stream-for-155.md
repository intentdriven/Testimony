---
schema_version: 1
id: "iss-2612281641576880"
slug: "comparing-a-copied-source-stream-for-155"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/timeline.go"
remedy: "Compare new evidence using the same ordered merge traversal without retaining a second full set of rows."
resolution: "The chronological comparison consumes one proposed entry at a time. In five pairs, median resident memory for copied inputs falls from 92,504,064 to 64,323,584 bytes. Every trial leaves the timeline unchanged."
impact: fix
resolved_by:
  intent: "itd-2612281445307644"
  spec: "spc-2612281448064313"
---

Comparing a copied source stream for 155,000 clicks raises status memory from 29 MB to 97 MB because the input and a complete proposed timeline coexist in memory.
