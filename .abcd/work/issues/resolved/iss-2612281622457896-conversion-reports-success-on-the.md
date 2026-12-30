---
schema_version: 1
id: "iss-2612281622457896"
slug: "conversion-reports-success-on-the"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/ffmpeg.go"
remedy: "Fail conversion on a reported decoding error before publishing the recording."
resolution: "The converter enables strict conversion errors. TestConvertAudioIntegration rejects a cut-off WAV and preserves the earlier evidence. A real command trial rejects the partial recording before speech recognition."
impact: fix
resolved_by:
  intent: "itd-2612281445280803"
  spec: "spc-2612281448041220"
---

Conversion reports success on the playable prefix of a cut-off WAV. Transcription can silently replace complete evidence with a shorter recording.
