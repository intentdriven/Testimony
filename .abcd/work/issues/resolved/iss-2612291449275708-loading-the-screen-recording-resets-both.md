---
schema_version: 1
id: "iss-2612291449275708"
slug: "loading-the-screen-recording-resets-both"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/replay.js"
remedy: "Set the default speed before assigning either media source and verify the chosen speed after playback starts."
resolution: "The default and current playback rates on both media elements use the timeline preference. The 1.5× case passes for raw and indexed recordings."
impact: fix
resolved_by:
  intent: "itd-2612291347570955"
  spec: "spc-2612291347588394"
---

Loading the screen recording resets both players to 1× even when the reviewer chooses 1.5× on the timeline.
