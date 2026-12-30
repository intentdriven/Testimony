---
schema_version: 1
id: "iss-2612292334362036"
slug: "an-explicit-session-directory-with-an"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/cli.go"
remedy: "Apply the session marker check to explicit selections while preserving the separate file-only review contract."
resolution: "Both merge and report refuse an unrelated manifest with status 2. The CLI preserves the handwritten report, creates no timeline and accepts standalone findings review with either spelling."
impact: fix
---

An explicit session directory with an unrelated app manifest allows merge and report to create a timeline and overwrite an unrelated report.
