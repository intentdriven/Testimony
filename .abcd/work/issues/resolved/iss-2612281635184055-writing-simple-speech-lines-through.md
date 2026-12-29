---
schema_version: 1
id: "iss-2612281635184055"
slug: "writing-simple-speech-lines-through"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/report/report.go"
remedy: "Append the formatted clock and rendered speaker and text directly to the Markdown builder."
resolution: "The allocation guard passes with both Go JSON decoders. The differential comparison matches 432 pairs of Markdown reports."
impact: fix
resolved_by:
  intent: "itd-2612281445307644"
  spec: "spc-2612281448064313"
---

Writing simple speech lines through general formatting adds 6,174 allocations above full decoding for 2,048 utterances, even after compacting timeline entries.
