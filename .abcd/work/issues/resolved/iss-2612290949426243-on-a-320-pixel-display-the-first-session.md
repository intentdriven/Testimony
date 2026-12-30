---
schema_version: 1
id: "iss-2612290949426243"
slug: "on-a-320-pixel-display-the-first-session"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Narrow and enlarged browser layout comparison, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.css"
remedy: "Keep decorative artwork inside its container and let text, actions and the sample wrap with the viewport."
resolution: "The sample preview fits at 320 pixels with standard and doubled text. The browser checks assert no sideways overflow in the welcome screen, drawer, session panes and dialogs."
impact: fix
resolved_by:
  intent: "itd-2612290948225168"
  spec: "spc-2612290949110170"
---

On a 320-pixel display the first-session view stretches to 380 pixels. The waveform and sample invitation extend beyond the right edge.
