---
schema_version: 1
id: "iss-2612281649462099"
slug: "a-merge-of-155-000-chronological-events"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/timeline.go"
remedy: "Interleave chronological inputs during atomic writing and keep the full stable sort only for unordered evidence."
resolution: "Five paired 155,000-event merges produce identical files, with median peak resident memory falling from 71,303,168 to 55,050,240 bytes. The stable-order tests and exact row limits pass."
impact: fix
resolved_by:
  intent: "itd-2612281445307644"
  spec: "spc-2612281448064313"
---

A merge of 155,000 chronological events retains all generated output rows before writing a single one. A local run reaches 71 MB of resident memory.
