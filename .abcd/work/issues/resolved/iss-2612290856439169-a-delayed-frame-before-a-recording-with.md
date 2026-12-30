---
schema_version: 1
id: "iss-2612290856439169"
slug: "a-delayed-frame-before-a-recording-with"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local browser playback and capture checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/timeline.js"
remedy: "Stop the display clock at the start of audible media and let the recording advance from its first sample."
resolution: "The compact browser fixture delivers a first frame after 750 ms. A half-second recording at 0.1 seconds starts at the intended offset and finishes at 0.6 seconds while further frames are held."
impact: fix
resolved_by:
  intent: "itd-2612281446379396"
  spec: "spc-2612281448080445"
---

A delayed frame before a recording with a positive start offset can silently skip the first words or the whole clip.
