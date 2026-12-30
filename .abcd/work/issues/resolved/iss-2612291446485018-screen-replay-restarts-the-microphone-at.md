---
schema_version: 1
id: "iss-2612291446485018"
slug: "screen-replay-restarts-the-microphone-at"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/replay.js"
remedy: "Suspend the playback loop and microphone together until the player reports that it is playing again."
resolution: "Replay cancels the animation loop and pauses the microphone on waiting. The browser checks a stalled frame, resumption, mute, a second play and closure."
impact: fix
resolved_by:
  intent: "itd-2612291347570955"
  spec: "spc-2612291347588394"
---

Screen replay restarts the microphone at the next repaint while the video waits for a frame. Speech drifts ahead of the action.
