---
schema_version: 1
id: "iss-2612290901396245"
slug: "dragging-to-the-end-while-play-waits-for"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local browser playback and capture checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/timeline.js"
remedy: "Keep track of whether Play requested a replay. Let a later seek supersede that request and stop at a true end."
resolution: "A held recording with a 224.5-second transcript reproduces the rewind. With metadata released, the seek stays at the end and the control returns to Play recording. The compact browser diagnostic completes in 6.10 seconds."
impact: fix
resolved_by:
  intent: "itd-2612281446379396"
  spec: "spc-2612281448080445"
---

Dragging to the end while Play waits for a recording can restart playback at the beginning when metadata arrives.
