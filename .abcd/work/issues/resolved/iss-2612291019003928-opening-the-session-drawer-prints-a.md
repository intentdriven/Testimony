---
schema_version: 1
id: "iss-2612291019003928"
slug: "opening-the-session-drawer-prints-a"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Responsive browser and keyboard checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Keep the named dismissal target free of printed text and the close control in the drawer header."
resolution: "The drawer check verifies an empty backdrop and keyboard dismissal. Desktop and compact screenshots retain a single visible close control."
impact: fix
resolved_by:
  intent: "itd-2612290948225168"
  spec: "spc-2612290949110170"
---

Opening the session drawer prints a second close label across the dimmed welcome page.
