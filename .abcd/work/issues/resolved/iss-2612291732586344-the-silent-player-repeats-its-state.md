---
schema_version: 1
id: "iss-2612291732586344"
slug: "the-silent-player-repeats-its-state"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local player and speech guide review, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/timeline.js"
remedy: "Name each track separately and align the playback mode with Speech and Events."
resolution: "Browser checks cover both tracks, each track alone and neither track, without an extra hint or a combined badge."
impact: fix
resolved_by:
  intent: "itd-2612291521091125"
  spec: "spc-2612291521498808"
---

The silent player repeats its state under the timeline and presents the two track indicators as one labelled badge.
