---
schema_version: 1
id: "iss-2612291702144349"
slug: "when-review-hides-irrelevant-flags-by"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "CLI help and installer review, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/cli.go"
remedy: "Keep all review flags visible to validation. Filter only the help and test that malformed calls leave decisions unchanged."
resolution: "All review flags participate in missing-value validation. The named help filters them for display. The regression checks three malformed calls, unchanged judgement data and an explicit literal filename."
impact: fix
resolved_by:
  intent: "itd-2612281445295177"
  spec: "spc-2612281448053288"
---

When review hides irrelevant flags by omitting them from its parser, a missing edit argument can consume a queue flag as a file name.
