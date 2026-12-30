---
schema_version: 1
id: "iss-2612291018497846"
slug: "forced-colours-combined-with-a-dark"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Responsive browser and keyboard checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.css"
remedy: "Use the browser’s paired system colours for controls, text and canvas markers."
resolution: "The dark forced-colour profile at 901 pixels measures nine controls against their composed backgrounds. Every ratio is at least 4.5 to 1. The screenshot also shows both shapes on the timeline."
impact: fix
resolved_by:
  intent: "itd-2612290948225168"
  spec: "spc-2612290949110170"
---

Forced colours combined with a dark appearance make the record button, current session and playback controls unreadable in the first layout pass.
