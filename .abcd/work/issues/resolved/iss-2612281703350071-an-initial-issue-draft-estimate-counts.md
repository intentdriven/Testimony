---
schema_version: 1
id: "iss-2612281703350071"
slug: "an-initial-issue-draft-estimate-counts"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/coderefs/render.go"
remedy: "Restrict steps to the eligible time prefix and bound the initial reservation for speech-heavy windows."
resolution: "TestIssueStepsAvoidOversizedReservation verifies both cases. Median allocated bytes on 100 findings with 7,000 later clicks fall from 21,259,212 to 4,522,832. Shared and disjoint cases show similar costs to the preceding build."
impact: fix
resolved_by:
  intent: "itd-2612281445307644"
  spec: "spc-2612281448064313"
---

An initial issue draft estimate counts speech and events beyond each finding. A window with no printable steps can reserve 16 MiB of text storage.
