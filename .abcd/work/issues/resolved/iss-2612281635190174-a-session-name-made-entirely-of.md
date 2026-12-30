---
schema_version: 1
id: "iss-2612281635190174"
slug: "a-session-name-made-entirely-of"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/status.go"
remedy: "Check the actual displayed name for content before presenting a session summary."
resolution: "An invisible name, a mixture with spaces and a byte order mark each trigger the missing name diagnostic. The built status command reproduces the diagnostic."
impact: fix
resolved_by:
  intent: "itd-2612281446385526"
  spec: "spc-2612281448085519"
---

A session name made entirely of invisible characters produces a blank status heading and a successful exit.
