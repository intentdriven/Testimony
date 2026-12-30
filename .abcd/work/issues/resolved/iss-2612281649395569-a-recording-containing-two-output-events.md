---
schema_version: 1
id: "iss-2612281649395569"
slug: "a-recording-containing-two-output-events"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cast/cast.go"
remedy: "Distinguish absent output events from events without text and report how many are empty."
resolution: "The empty output case of TestRefusalsLeaveTheSessionUnchanged and both real CLI imports name two empty outputs without writing an interaction stream."
impact: fix
resolved_by:
  intent: "itd-2612281445293471"
  spec: "spc-2612281448055451"
---

A recording containing two output events with empty strings is reported as containing no output events.
