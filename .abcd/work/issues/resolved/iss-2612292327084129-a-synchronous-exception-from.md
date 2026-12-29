---
schema_version: 1
id: "iss-2612292327084129"
slug: "a-synchronous-exception-from"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/screen.js"
remedy: "Finish failed encoders through the existing partial-video recovery path, stop the shared track, and offer to save the audio."
resolution: "The recorder detaches failed callbacks, stops the tracks, and settles the stop operation with the available chunks. A synthetic failure and Firefox recovery flow both passed."
impact: fix
---

A synchronous exception from MediaRecorder.stop while finishing a screen recording rejects the video promise. The dialog stays busy and hides a usable microphone recording.
