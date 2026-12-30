---
schema_version: 1
id: "iss-2612292334364510"
slug: "an-output-path-that-traverses-a-linked"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/cli.go"
remedy: "Resolve the original parent once for validation and writing, keeping the final component subject to no-follow checks."
resolution: "The CLI resolves the original parent before both session guards and publication. Regression tests preserve the manifest and findings, keep mapping requests outside the session and allow an exterior destination."
impact: fix
---

An output path that traverses a linked folder followed by a parent component can pass session-file checks against one folder and replace evidence in another. Mapping requests can also end up inside the session.
