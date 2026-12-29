---
schema_version: 1
id: "iss-2612281714397796"
slug: "loading-a-timeline-for-analysis-or-the"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/timeline.go"
remedy: "Validate each row during decoding and retain just the final entry, keeping file diagnostics in the original order."
resolution: "BenchmarkReadTimelineRows compares 30,000 decoded and validated rows. The difference shrinks from 1,441,811 to 128 allocated bytes. The status and full reader error cases agree."
impact: fix
resolved_by:
  intent: "itd-2612281445307644"
  spec: "spc-2612281448064313"
---

Loading a timeline for analysis or the browser materialises both the original rows and a validated array. The second array adds 48 bytes for every entry.
