---
schema_version: 1
id: "iss-2612292321367010"
slug: "microphone-and-screen-capture-pass-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/record/recorders.go"
remedy: "Keep the destination explicitly local with the same path helper used for conversion."
resolution: "Both microphone and screen command builders mark ambiguous relative filenames explicitly local. The argument tests and real conversion integration pass."
impact: fix
---

Microphone and screen capture pass a relative output beginning with a dash or containing a colon in the first component directly to FFmpeg. It can interpret the destination as an option or a protocol.
