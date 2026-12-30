---
schema_version: 1
id: "iss-2612291547237997"
slug: "a-saved-wav-can-be-present-but"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/timeline.js"
remedy: "Use the player’s current audio availability for video replay and the timeline label together."
resolution: "The screen player opens video without narration controls when the timeline cannot decode its WAV. A browser test checks both a damaged recording and an invalid offset while exercising silent Play and Watch screen."
impact: fix
resolved_by:
  intent: "itd-2612291521091125"
  spec: "spc-2612291521498808"
---

A saved WAV can be present but undecodable. The timeline warns and shows silent playback while the screen player offers narration and opens the same damaged file again.
