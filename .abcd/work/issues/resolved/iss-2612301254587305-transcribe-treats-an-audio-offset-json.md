---
schema_version: 1
id: "iss-2612301254587305"
slug: "transcribe-treats-an-audio-offset-json"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Release preparation for v0.5.0: changes listed in the changelog without a record"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/transcribe.go"
remedy: "Require offset_seconds and refuse the file with the guidance a malformed file gets."
resolution: "transcribe refuses the file and says how to fix it."
impact: fix
---

transcribe treats an audio.offset.json without offset_seconds as an offset of zero, so speech and events silently move apart.
