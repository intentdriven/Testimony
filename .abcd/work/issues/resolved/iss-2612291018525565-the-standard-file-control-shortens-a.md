---
schema_version: 1
id: "iss-2612291018525565"
slug: "the-standard-file-control-shortens-a"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Responsive browser and keyboard checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/ui.js"
remedy: "Keep the native picker and display the selected name as text that can wrap in its label."
resolution: "The 320-pixel double-text and dark desktop checks validate a long audio name and form bounds. A selection retains native file and keyboard handling."
impact: fix
resolved_by:
  intent: "itd-2612290948225168"
  spec: "spc-2612290949110170"
---

The standard file control shortens a selected file name so that reviewers cannot distinguish two long names ending in different suffixes.
