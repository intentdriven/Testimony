---
schema_version: 1
id: "iss-2612292321368949"
slug: "a-browser-transcription-starts-its"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/transcribe.go"
remedy: "Check the combined timeline destination before conversion or speech recognition."
resolution: "Browser transcription checks the timeline destination up front. A marker verifies no recognition runs for a read-only timeline."
impact: fix
---

A browser transcription starts its recognizer before noticing that the destination timeline is read-only.
