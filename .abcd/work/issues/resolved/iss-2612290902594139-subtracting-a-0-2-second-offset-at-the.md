---
schema_version: 1
id: "iss-2612290902594139"
slug: "subtracting-a-0-2-second-offset-at-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local browser playback and capture checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/timeline.js"
remedy: "Use the end of the recording on the session clock to decide when seeking and playback are allowed."
resolution: "Firefox reproduces the extra media seek at 0.7 seconds. The updated test issues zero media seeks and continues past 0.8 seconds on the longer transcript."
impact: fix
resolved_by:
  intent: "itd-2612281446379396"
  spec: "spc-2612281448080445"
---

Subtracting a 0.2-second offset at the exact end of a half-second clip rounds the time back inside the recording. Starting the silent tail attempts a media seek and playback.
