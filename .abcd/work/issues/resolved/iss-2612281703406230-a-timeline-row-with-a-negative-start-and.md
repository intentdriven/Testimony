---
schema_version: 1
id: "iss-2612281703406230"
slug: "a-timeline-row-with-a-negative-start-and"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/timeline.go"
remedy: "Compare effective speech end times using the same rule as the report, including absent and inverted spans."
resolution: "TestStatusComparesEffectiveSpeechTimes reproduces the missed change at zero and false differences at negative times. Both cases use the report timing rule."
impact: fix
resolved_by:
  intent: "itd-2612281445293471"
  spec: "spc-2612281448055451"
---

A timeline row with a negative start and no end can compare equal to new speech ending at zero. The resulting status suggestion overlooks a change to the join window.
