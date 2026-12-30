---
schema_version: 1
id: "iss-2612281641554271"
slug: "the-bare-terminal-start-screen-suggests"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/terminal.go"
remedy: "Include an explicit local session root in both suggestions only if the standard root is unavailable."
resolution: "A real terminal with no home prints the explicit output flag on both commands and the suggested sample runs successfully. Normal startup and help are unchanged."
impact: fix
resolved_by:
  intent: "itd-2612281446385526"
  spec: "spc-2612281448085519"
---

The bare terminal start screen suggests sample and browser commands that fail when the home directory is unset or relative.
