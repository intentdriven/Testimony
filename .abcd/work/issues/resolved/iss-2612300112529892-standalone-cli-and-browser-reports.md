---
schema_version: 1
id: "iss-2612300112529892"
slug: "standalone-cli-and-browser-reports"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/cli.go"
remedy: "Take the session lock while preparing a standalone report. Release it before streaming the download or writing the terminal confirmation."
resolution: "A CLI report exits 1 and a browser report returns 409 while a merge or verdict holds its lock. Both succeed after release. The download test verifies that a slow client leaves the session free."
impact: fix
---

Standalone CLI and browser reports render successfully during a locked merge. A report can combine the earlier timeline with a newer set of findings.
