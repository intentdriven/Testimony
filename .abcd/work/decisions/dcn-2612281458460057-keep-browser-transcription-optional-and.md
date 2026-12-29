---
id: dcn-2612281458460057
slug: keep-browser-transcription-optional-and
date: 2026-12-28
door: two-way
risk: low
reverse: "Remove the optional job controls while retaining playback, recording and CLI transcription."
files: ["internal/webui/speech.go", "internal/webui/speech_test.go"]
---
2026-12-28 — Keep browser transcription optional and explicitly local. Resolve an installed whisper.cpp engine and model, permit one active job and keep audio usable when setup is missing or the job is cancelled.
