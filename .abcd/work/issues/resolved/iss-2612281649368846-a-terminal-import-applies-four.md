---
schema_version: 1
id: "iss-2612281649368846"
slug: "a-terminal-import-applies-four"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cast/cast.go"
remedy: "Use the common signed offset formatter on the milliseconds that actually place the events."
resolution: "TestImportPrintsRecordedMilliseconds and both live cast formats show +0.004s. Ordinary offsets retain two decimal places."
impact: fix
resolved_by:
  intent: "itd-2612281445293471"
  spec: "spc-2612281448055451"
---

A terminal import applies four milliseconds while logging an offset of +0.00 seconds.
