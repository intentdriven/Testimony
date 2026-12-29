---
schema_version: 1
id: "iss-2612290949428336"
slug: "the-interface-fixes-the-root-to-14"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Narrow and enlarged browser layout comparison, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.css"
remedy: "Scale interface text from the browser default. Reflow controls, dialogs and reading areas as the user increases the size."
resolution: "The acceptance fixture sets the default font to 32 pixels and verifies that the root and sample respond. It exercises review, selection, import and session details at 320 pixels with reduced motion."
impact: fix
resolved_by:
  intent: "itd-2612290948225168"
  spec: "spc-2612290949110170"
---

The interface fixes the root to 14 pixels and declares text sizes in pixels. A larger default browser font leaves welcome and evidence text unchanged.
