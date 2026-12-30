---
schema_version: 1
id: "iss-2612291018591272"
slug: "the-initial-sample-button-label"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Responsive browser and keyboard checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Use the visible action names and attach the time, quotation and summary as a description."
resolution: "The browser verifies both accessible names and resolves the three description targets on the welcome screen. The same test uses Escape from the focused drawer control."
impact: fix
resolved_by:
  intent: "itd-2612290948225168"
  spec: "spc-2612290949110170"
---

The initial sample button label overrides the quotation, its time and the silent replay information for screen readers. The library shortcut announces an action that differs from the visible one.
