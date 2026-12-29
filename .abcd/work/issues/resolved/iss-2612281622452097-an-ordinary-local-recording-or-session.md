---
schema_version: 1
id: "iss-2612281622452097"
slug: "an-ordinary-local-recording-or-session"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/ffmpeg.go"
remedy: "Qualify ambiguous inputs and conversion destinations as relative files without rewriting intermediate path components."
resolution: "The conversion and timestamp commands use the same local path rule. TestConvertAudioIntegration covers relative paths. The real M4A trials retain a 0.75 second offset on all six cases."
impact: fix
resolved_by:
  intent: "itd-2612281445280803"
  spec: "spc-2612281448041220"
---

An ordinary local recording or session directory beginning with a dash or containing a colon in its first path component can lose its offset or fail to convert.
