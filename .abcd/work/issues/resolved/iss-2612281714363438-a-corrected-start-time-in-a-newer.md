---
schema_version: 1
id: "iss-2612281714363438"
slug: "a-corrected-start-time-in-a-newer"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/status.go"
remedy: "When the manifest is newer, compare the saved event positions with the same interactions on the corrected clock."
resolution: "TestStatusDetectsChangedInteractionAnchor distinguishes an app label edit from a 100 millisecond adjustment. Only the clock change leads to a merge."
impact: fix
resolved_by:
  intent: "itd-2612281445293471"
  spec: "spc-2612281448055451"
---

A corrected start time in a newer manifest moves the captured interactions. Status can still recommend a report with the old clock when the interaction file is unchanged.
