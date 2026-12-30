---
schema_version: 1
id: "iss-2612290949428489"
slug: "timeline-timestamps-in-the-light"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Narrow and enlarged browser layout comparison, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.css"
remedy: "Use shared text tokens with sufficient contrast across surfaces, themes, selections and feedback states."
resolution: "The shared secondary text colour meets 4.5 to 1 on white and dark paper. The browser screen review covers timestamps and captions in the library, selected evidence and review states."
impact: fix
resolved_by:
  intent: "itd-2612290948225168"
  spec: "spc-2612290949110170"
---

Timeline timestamps in the light appearance measure 4.25 to 1 on white, below the design guide minimum of 4.5 to 1. The muted library message fails the same check.
