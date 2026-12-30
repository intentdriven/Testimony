---
id: dcn-2612281652109337
slug: the-local-speech-path-rejects-incomplete
date: 2026-12-28
door: two-way
risk: low
reverse: "Keep the recording and allow the operator to run transcription separately after checking the interactions."
files: ["internal/transcribe/ffmpeg.go", "internal/transcribe/transcribe.go", "internal/transcribe/whispercpp.go"]
---
2026-12-28 — The local speech path rejects incomplete conversions and checks outstanding interactions before starting recognition. The additional validation applies only to sessions with unmerged interactions. A cancelled browser job owns its recogniser process group.
