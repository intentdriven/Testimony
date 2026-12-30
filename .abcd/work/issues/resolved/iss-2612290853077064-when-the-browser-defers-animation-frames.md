---
schema_version: 1
id: "iss-2612290853077064"
slug: "when-the-browser-defers-animation-frames"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local browser playback and capture checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/timeline.js"
remedy: "Use native media progress and end events to update playback while inside the recording. Retain the display clock for intervals outside it."
resolution: "The compact Firefox regression reproduces the stale playhead and passes after the change. With animation callbacks held, an independent browser advances a 1.2-second synthetic recording to its final position and returns the control to Play recording."
impact: fix
resolved_by:
  intent: "itd-2612281446379396"
  spec: "spc-2612281448080445"
---

When the browser defers animation frames during audio playback, the recording can finish while the playhead stays at zero and the transport still offers Pause.
