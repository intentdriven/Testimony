---
schema_version: 1
id: "iss-2612291534474762"
slug: "at-double-text-size-the-events-key-wraps"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.css"
remedy: "Keep the two keys in a group that can wrap together without clipping on a phone."
resolution: "Keep both timeline keys in one wrapping group. A phone view at double text size shows both at the same height with no clipping."
impact: fix
resolved_by:
  intent: "itd-2612291521091125"
  spec: "spc-2612291521498808"
---

At double text size the Events key wraps beneath a media indicator while Speech remains on the first line.
