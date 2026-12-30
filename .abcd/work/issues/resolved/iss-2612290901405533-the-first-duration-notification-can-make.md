---
schema_version: 1
id: "iss-2612290901405533"
slug: "the-first-duration-notification-can-make"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local browser playback and capture checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/timeline.js"
remedy: "Use the recording end established by the metadata handler to decide when replay is possible."
resolution: "The compact Firefox test presses Play on durationchange before loadedmetadata. A selection at 0.3 seconds stays in place. A separate check covers playback requested before both events."
impact: fix
resolved_by:
  intent: "itd-2612281446379396"
  spec: "spc-2612281448080445"
---

The first duration notification can make the recording length readable before the timeline reflects it. Pressing Play in that interval still loses the chosen final event.
