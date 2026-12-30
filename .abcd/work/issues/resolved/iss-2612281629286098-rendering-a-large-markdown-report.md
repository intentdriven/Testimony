---
schema_version: 1
id: "iss-2612281629286098"
slug: "rendering-a-large-markdown-report"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/report/report.go"
remedy: "Read validated events and speech sequentially, storing only the fields needed for display and time joins."
resolution: "The same large synthetic report fits below the 64 MiB comparison target. The differential check matches 432 pairs across six windows and 72 sessions."
impact: fix
resolved_by:
  intent: "itd-2612281445307644"
  spec: "spc-2612281448064313"
---

Rendering a large Markdown report retains the entire timeline, including payload maps and word alignments that the report never prints.
