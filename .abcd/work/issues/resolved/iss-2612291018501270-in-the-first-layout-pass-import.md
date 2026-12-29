---
schema_version: 1
id: "iss-2612291018501270"
slug: "in-the-first-layout-pass-import"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Responsive browser and keyboard checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.css"
remedy: "End the sheet at the action bar and bring a failed submission into view. Allow taller content to scroll at enlarged sizes."
resolution: "The browser verifies the error under the pointer and the action bar at the bottom of the dialog in the 320, 390 and 1,440 pixel checks."
impact: fix
resolved_by:
  intent: "itd-2612290948225168"
  spec: "spc-2612290949110170"
---

In the first layout pass import validation is below the visible sheet at 320 pixels. At 390 pixels a second field peeks out below the fixed save action.
