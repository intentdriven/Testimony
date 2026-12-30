---
schema_version: 1
id: "iss-2612302101048931"
slug: "negated-checks-in-ci-cannot-fail"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "Adding a preflight"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/ci.yml"
remedy: "Write each check so that finding the text ends the step with an error."
resolution: "Finding the text now ends the step with an error."
impact: internal
resolved_by:
  commit: "fc1615f8fe4963ece1562579c2d834a021742801"
---

Two checks in the terminal import step of CI cannot fail. The step runs under `set -e`, which ignores a command negated with `!`, so `! grep -q` passes whether or not the text is there. They were meant to show that the offset line stays off standard output and that an input event never reaches the derived text.
