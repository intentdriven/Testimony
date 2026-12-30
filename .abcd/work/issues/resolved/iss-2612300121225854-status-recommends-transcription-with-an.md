---
schema_version: 1
id: "iss-2612300121225854"
slug: "status-recommends-transcription-with-an"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/status.go"
remedy: "Check the transcript destination when offering to transcribe a recording and keep the status command read-only."
resolution: "Check the transcript destination for saved audio. With an empty read-only transcript, status points to permissions and offers transcription when access returns."
impact: fix
---

Status recommends transcription with an empty, read-only transcript that the command refuses to replace.
