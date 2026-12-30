---
schema_version: 1
id: "iss-2612302115593051"
slug: "preflight-ignores-workflow-settings"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of make preflight"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/tests/preflight.sh"
remedy: "Stop with an error when the workflow has either setting."
resolution: "Preflight stops with an error at either setting."
impact: internal
resolved_by:
  commit: "994da6eade5d024ba13ed3320d3ce866bf8d6c33"
---

make preflight ignores a workflow-wide `env:` or `defaults:` in the CI workflow without saying so. Its steps would then run differently from CI and could still earn a receipt. The workflow has neither today.
