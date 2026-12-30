---
schema_version: 1
id: "iss-2612300002168494"
slug: "missing-model-diagnostics-insert-a"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/whispercpp.go"
remedy: "Keep path resolution intact. Only offer commands for simple model names, and quote invalid names as data in diagnostics."
resolution: "Only simple names can generate shell commands. Names with punctuation, spaces, or newlines receive quoted file guidance without a command. Regression cases pass."
impact: fix
---

Missing model diagnostics insert a supplied model name directly into a copyable shell recipe, even when it contains shell punctuation.
