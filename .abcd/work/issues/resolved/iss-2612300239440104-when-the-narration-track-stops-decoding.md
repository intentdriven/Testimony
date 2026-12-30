---
schema_version: 1
id: "iss-2612300239440104"
slug: "when-the-narration-track-stops-decoding"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/replay.js"
remedy: "Clear the narration state when audio fails, retain the error, and keep video usable."
resolution: "Set the narration state to off before disabling the control. A real decoding error in the local sample leaves the button off, explains the missing audio, and keeps the video playing."
impact: fix
---

When the narration track stops decoding, the disabled switch still tells assistive technology the microphone is on.
