---
schema_version: 1
id: "iss-2612300112535465"
slug: "status-points-to-merge-or-report-even"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/status.go"
remedy: "Inspect destination metadata without opening for writes. Keep the evidence summary and explain the blocked path."
resolution: "The read-only status screen retains review counts and names the blocked file instead of suggesting a command that will fail."
impact: fix
---

Status points to merge or report even when the file that command must replace is read-only.
