---
schema_version: 1
id: "iss-2612290853081968"
slug: "starting-playback-while-the-transcript"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local browser playback and capture checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/timeline.js"
remedy: "Remember the requested position during loading. Start the clock on metadata arrival only if the reviewer still wants playback."
resolution: "A controlled 250 ms frame before metadata reproduces the lost position. The compact browser check preserves the requested time, handles a pause during loading and resumes at a selected tie in the silent tail once the recording is ready."
impact: fix
resolved_by:
  intent: "itd-2612281446379396"
  spec: "spc-2612281448080445"
---

Starting playback while the transcript is visible but the recording is still loading advances the timeline silently. The first words can be skipped when the media becomes available.
