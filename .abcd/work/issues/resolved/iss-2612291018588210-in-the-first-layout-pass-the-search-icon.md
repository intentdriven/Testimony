---
schema_version: 1
id: "iss-2612291018588210"
slug: "in-the-first-layout-pass-the-search-icon"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Responsive browser and keyboard checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.css"
remedy: "Give the transcript filters and search a compact row while preserving the button targets."
resolution: "The 901-pixel browser test checks filter and search alignment and target sizes. Additional measurements cover the adjacent width, 711 pixels and 125 per cent text."
impact: fix
resolved_by:
  intent: "itd-2612290948225168"
  spec: "spc-2612290949110170"
---

In the first layout pass the search icon wraps onto a line of its own beside an open library at 901 pixels.
