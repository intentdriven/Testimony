---
schema_version: 1
id: "iss-2612281622458455"
slug: "a-wav-with-a-valid-header-and-no-samples"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/ffmpeg.go"
remedy: "Require the converter to produce a non-empty media stream."
resolution: "FFmpeg aborts on empty output. The empty WAV case of TestConvertAudioIntegration fails before recognition and the earlier recording remains usable."
impact: fix
resolved_by:
  intent: "itd-2612281445280803"
  spec: "spc-2612281448041220"
---

A WAV with a valid header and no samples can replace a usable recording when the converter returns success.
