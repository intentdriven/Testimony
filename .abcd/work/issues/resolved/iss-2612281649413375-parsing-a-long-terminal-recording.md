---
schema_version: 1
id: "iss-2612281649413375"
slug: "parsing-a-long-terminal-recording"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cast/scan.go"
remedy: "Reuse a fully reset tuple for each record, preserving incomplete row checks."
resolution: "A parser benchmark moves from nine allocations to four per event and from 344 to 232 bytes. TestScanRejectsIncompleteEventAfterValidEvent checks reuse after a complete event."
impact: fix
resolved_by:
  intent: "itd-2612281445307644"
  spec: "spc-2612281448064313"
---

Parsing a long terminal recording allocates new storage for each event tuple and its fields.
