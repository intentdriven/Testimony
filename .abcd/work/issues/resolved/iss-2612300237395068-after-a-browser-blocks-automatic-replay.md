---
schema_version: 1
id: "iss-2612300237395068"
slug: "after-a-browser-blocks-automatic-replay"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/replay.js"
remedy: "Clear a blocked track prompt only when playback resumes. Preserve any separate recording or duration warning."
resolution: "Refresh guidance after successful video playback and on each narration choice. Synthetic permission denials in Chromium exercise both tracks, including turning narration on while the video remains paused. The prompts clear and both tracks resume."
impact: fix
---

After a browser blocks automatic replay, the player keeps asking for Play or Narration even while both tracks are running.
