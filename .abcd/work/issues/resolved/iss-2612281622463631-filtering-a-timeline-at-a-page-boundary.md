---
schema_version: 1
id: "iss-2612281622463631"
slug: "filtering-a-timeline-at-a-page-boundary"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/timeline.js"
remedy: "Retain the explicitly selected row by identity across filter and metadata changes."
resolution: "The browser checks preserve the first of two entries at 99 seconds across filtering, search and paging. Playback still follows the audio clock."
impact: fix
resolved_by:
  intent: "itd-2612281446379396"
  spec: "spc-2612281448080445"
---

Filtering a timeline at a page boundary moves the selection away from the chosen utterance when two entries share a clock value.
