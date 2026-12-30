---
schema_version: 1
id: "iss-2612300126318456"
slug: "a-browser-transcription-blocked-by-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/speech.go"
remedy: "Return a conflict with guidance to wait and retry, keeping the existing recording intact."
resolution: "Return HTTP 409 while another command holds the session. Real local recognition of synthetic speech succeeds on the same recording after unlock."
impact: fix
---

A browser transcription blocked by a concurrent CLI command blames the recording or engine even though the same request succeeds when the command finishes.
