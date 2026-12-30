---
schema_version: 1
id: "iss-2612300016529006"
slug: "a-local-tiny-english-model-overrides-an"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/whispercpp.go"
remedy: "Explain an incompatible language and model clearly and prevent unintended language changes from going unnoticed."
resolution: "An English-only model is refused for any other language before audio is processed, in the CLI and the browser"
impact: fix
resolved_by:
  commit: "735ecfe"
---

A local Tiny English model overrides an explicit French request. The CLI saves an English transcript and the browser can report this configuration as ready.
