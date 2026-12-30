---
schema_version: 1
id: "iss-2612281649383550"
slug: "the-input-code-consumes-a-slot-in-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cast/cast.go"
remedy: "Count input separately from the bounded set of other codes."
resolution: "TestInputDoesNotConsumeOtherCodeSlots and live checks keep all 16 other codes visible in either order."
impact: fix
resolved_by:
  intent: "itd-2612281445293471"
  spec: "spc-2612281448055451"
---

The input code consumes a slot in the summary of other ignored event codes. Moving input to the end changes which codes a reader sees.
