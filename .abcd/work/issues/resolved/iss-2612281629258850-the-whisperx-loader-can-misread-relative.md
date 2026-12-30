---
schema_version: 1
id: "iss-2612281629258850"
slug: "the-whisperx-loader-can-misread-relative"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/whisperx.go"
remedy: "Use the existing local media path rule when passing the staged recording and output folder to WhisperX."
resolution: "A stand-in WhisperX loader using the installed FFmpeg receives the intended audio path and output folder in both cases. The actual WhisperX engine is outside this trial."
impact: fix
resolved_by:
  intent: "itd-2612281445280803"
  spec: "spc-2612281448041220"
---

The WhisperX loader can misread relative staging paths such as a clock-labelled folder or a leading dash, even after conversion succeeds.
