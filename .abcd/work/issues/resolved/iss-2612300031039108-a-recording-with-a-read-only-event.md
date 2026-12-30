---
schema_version: 1
id: "iss-2612300031039108"
slug: "a-recording-with-a-read-only-event"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/speech.go"
remedy: "Explain which output needs to be writable without exposing directory paths. Keep the preflight check ahead of the recogniser."
resolution: "The authenticated endpoint explains timeline.jsonl write permissions. The fixture verifies no local path is returned, no recognizer starts and the timeline stays byte-identical."
impact: fix
---

A recording with a read-only event timeline sends the user to check their language and speech model when transcription fails.
