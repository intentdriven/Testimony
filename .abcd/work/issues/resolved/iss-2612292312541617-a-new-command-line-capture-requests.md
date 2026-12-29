---
schema_version: 1
id: "iss-2612292312541617"
slug: "a-new-command-line-capture-requests"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/session/session.go"
remedy: "Use owner-only permissions for new libraries and session directories in every capture path. Preserve existing directory modes."
resolution: "New libraries and capture directories request owner-only access, including the preflight that runs before device detection. Tests verify nested and existing folders and a failed recorder lookup."
impact: fix
---

A new command-line capture requests shared folder permissions, including when a failed device check leaves a library behind. Other accounts with access to the parent can read study files.
