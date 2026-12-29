---
schema_version: 1
id: "iss-2612281635191241"
slug: "a-click-within-a-0-3-second-join-at-0"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/timeline.go"
remedy: "Preserve sub-microsecond precision while keeping computed bounds on the correct side of the nearest exact microsecond boundary."
resolution: "Signed and narrowed windows remain ordered in the regression cases. The actual report places this click exactly once under the first utterance."
impact: fix
resolved_by:
  intent: "itd-2612281445293471"
  spec: "spc-2612281448055451"
---

A click within a 0.3 second join at -0.281 seconds appears standalone when speech entries start immediately before and at 0.019 seconds. Mixing precise and floating addition can move a sorted window backwards.
