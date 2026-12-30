---
schema_version: 1
id: "iss-2612300321059444"
slug: "a-screen-recording-reports-an-unknown"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/replay.js"
remedy: "Recalculate the permitted clip range when the recording reports its duration. Retain the original evidence window, pause state, and current frame. Clear stale guidance without switching control modes."
resolution: "The player intersects each reported duration with the original evidence window. A browser-generated WebM initially reports an infinite duration and then 5.299 seconds. The live slider reaches 5.299 instead of 7.4 seconds, with matching frames and microphone timing. Tests cover shorter and longer measurements, paused playback, out-of-range clips, and native controls."
impact: fix
---

A screen recording reports an unknown duration at first and 5.3 seconds during playback. The clip slider still reaches 7.4 seconds. The native controls also keep a stale duration warning after the browser measures the video.
