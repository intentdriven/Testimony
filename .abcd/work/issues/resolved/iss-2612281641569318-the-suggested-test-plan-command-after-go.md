---
schema_version: 1
id: "iss-2612281641569318"
slug: "the-suggested-test-plan-command-after-go"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/cli.go"
remedy: "Resolve the local command package relative to the launching directory inside the current module."
resolution: "The printed commands from cmd and internal/cli each render the two sample tests with module downloads disabled. The root and cmd/testimony keep the short command form."
impact: fix
resolved_by:
  intent: "itd-2612281443293716"
  spec: "spc-2612281447591798"
---

The suggested test plan command after go run from a checkout subdirectory points to a missing command package.
