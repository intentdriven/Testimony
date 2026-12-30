---
schema_version: 1
id: "iss-2612291449274840"
slug: "a-video-with-an-unknown-duration-uses"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/replay.js"
remedy: "Retain the microphone switch alongside the browser controls and check it during playback of a durationless stream."
resolution: "Native playback controls keep a separate microphone button. A durationless clip keeps playing while the narration is muted."
impact: fix
resolved_by:
  intent: "itd-2612291347570955"
  spec: "spc-2612291347588394"
---

A video with an unknown duration uses the browser controls and hides the only switch for separate microphone narration.
