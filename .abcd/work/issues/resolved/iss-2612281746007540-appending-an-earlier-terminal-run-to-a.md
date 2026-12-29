---
schema_version: 1
id: "iss-2612281746007540"
slug: "appending-an-earlier-terminal-run-to-a"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/timeline.go"
remedy: "Sort original positions only for the input stream that needs it. Interleave speech and interactions as requested, retaining source positions for tie order and event numbering."
resolution: "TestOutOfOrderMergeBuildsOnlyRequestedRows holds the comparison below 32 allocations. With stable ordering the median allocated bytes per 30,000-event merge are 3,126,498 against 4,567,841. The CLI produces five identical pairs of 13,643,403-byte timelines."
impact: fix
resolved_by:
  intent: "itd-2612281445307644"
  spec: "spc-2612281448064313"
---

Appending an earlier terminal run to a click stream materialises every merged row before a freshness check can read the first one. Reading only the first of 4,096 out-of-order events allocates 12,036 objects.
