---
schema_version: 1
id: "iss-2612300112532436"
slug: "report-fully-reads-and-formats-a-session"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/cli.go"
remedy: "Check the destination before rendering and again at the atomic replacement."
resolution: "The CLI checks the report destination before decoding the timeline. A read-only file stays unchanged even with malformed input."
impact: fix
---

Report fully reads and formats a session before noticing that an existing report is read-only. With malformed input the destination problem is hidden.
