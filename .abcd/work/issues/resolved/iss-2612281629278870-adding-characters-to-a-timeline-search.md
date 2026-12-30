---
schema_version: 1
id: "iss-2612281629278870"
slug: "adding-characters-to-a-timeline-search"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/timeline.js"
remedy: "Restrict a refined query to the preceding match set. Recompute wider, replacement and source queries and retain unchanged results."
resolution: "The Firefox trial checks 60,000 events, including 2,500 matches. Extending the same query takes a median of 4 ms in five samples against 73 ms for the original callbacks."
impact: fix
resolved_by:
  intent: "itd-2612281446379396"
  spec: "spc-2612281448080445"
---

Adding characters to a timeline search rescans every row and collapses expanded evidence even when the visible matches are unchanged.
