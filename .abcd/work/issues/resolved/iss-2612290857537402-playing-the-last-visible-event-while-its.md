---
schema_version: 1
id: "iss-2612290857537402"
slug: "playing-the-last-visible-event-while-its"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local browser playback and capture checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/timeline.js"
remedy: "Only decide whether to replay from the beginning once the recording duration is available. Keep the selected time for a recording that continues past the event."
resolution: "The compact browser fixture holds metadata, selects the event at 0.3 seconds, presses Play and observes a seek to 0.2 seconds in the recording with a 0.1-second offset. Playback continues from the selected position."
impact: fix
resolved_by:
  intent: "itd-2612281446379396"
  spec: "spc-2612281448080445"
---

Playing the last visible event while its recording loads returns to the beginning, even when the recording continues beyond the event.
