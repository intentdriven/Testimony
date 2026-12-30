---
schema_version: 1
id: "iss-2612291534468087"
slug: "the-sample-shows-speech-and-clicks-but"
severity: "major"
category: "ux"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "examples/sample.go"
remedy: "Include synthetic speech and screen footage on the transcript clock in each fresh offline sample."
resolution: "The sample streams the embedded 82-second WAV and WebM into the new private session. Fresh copies support narration, screen replay at the Save quote, seeking and a complete linked ZIP. They need no speech tools."
impact: fix
resolved_by:
  intent: "itd-2612291521091125"
  spec: "spc-2612291521498808"
---

The sample shows speech and clicks but includes neither the voice nor screen recording. A new user cannot see the cause of the Save finding in the player.
