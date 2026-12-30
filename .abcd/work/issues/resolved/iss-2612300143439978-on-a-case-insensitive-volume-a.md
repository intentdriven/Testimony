---
schema_version: 1
id: "iss-2612300143439978"
slug: "on-a-case-insensitive-volume-a"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/cli.go"
remedy: "Compare directory identities along the resolved output ancestry and keep genuinely separate directories usable on case-sensitive volumes."
resolution: "Check each ancestor against the session by filesystem identity. The CLI preserves existing output under direct, linked, nested, and equivalent names, allows separate directories, and reports a missing manifest as a read failure."
impact: fix
---

On a case-insensitive volume a differently spelt path to the same session can receive a map request. The document contains the absolute repository path and can overwrite an existing hand-off.
