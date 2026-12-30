---
schema_version: 1
id: "iss-2612291019012113"
slug: "an-audio-timing-warning-beside-export"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Responsive browser and keyboard checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Place the warning with the session details and reserve room for the title."
resolution: "The 711-pixel fixture opens the bundled session with an invalid audio timing file. The warning and export remain visible and the title fits in two lines. A separate 901-pixel measurement also fits."
impact: fix
resolved_by:
  intent: "itd-2612290948225168"
  spec: "spc-2612290949110170"
---

An audio timing warning beside Export report squeezes even a short session title into fragments at the tablet breakpoint.
