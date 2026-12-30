---
schema_version: 1
id: "iss-2612292357031072"
slug: "an-input-only-cast-rejected-before"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cast/cast.go"
remedy: "Keep the input count on failure, and issue the archive disclosure only after the session files are published."
resolution: "Input-only rejection counts the events without claiming they were archived. Success still identifies both raw files and complete exports. Tests check the absent archive and both diagnostics."
impact: fix
---

An input-only cast rejected before publication still claims the keystrokes are retained in the session and its ZIP.
