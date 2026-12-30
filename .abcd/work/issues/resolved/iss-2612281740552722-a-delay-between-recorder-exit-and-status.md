---
schema_version: 1
id: "iss-2612281740552722"
slug: "a-delay-between-recorder-exit-and-status"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/record/record.go"
remedy: "Measure each recorder’s elapsed lifetime when its wait returns and publish it with the exit result before notifying the coordinator."
resolution: "TestExitClassificationUsesEachWaitTime distinguishes an immediate exit from a later one at the same observation. With two simulated recorder processes and 5.5 seconds of status delay, both get startup guidance instead of two mid-session diagnoses."
impact: fix
resolved_by:
  intent: "itd-2612281445280911"
  spec: "spc-2612281448036625"
---

A delay between recorder exit and status handling can turn an immediate device-open failure into a mid-session device fault. One coverage run exposed the timing dependency in the two-recorder startup test.
