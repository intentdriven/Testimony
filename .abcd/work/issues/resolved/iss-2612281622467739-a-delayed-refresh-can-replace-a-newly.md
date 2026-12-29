---
schema_version: 1
id: "iss-2612281622467739"
slug: "a-delayed-refresh-can-replace-a-newly"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Retain the latest local decision when a previously requested session refresh finishes later."
resolution: "The delayed-response browser check keeps the newly rejected finding visible instead of the older duplicate badge."
impact: fix
resolved_by:
  intent: "itd-2612281446379396"
  spec: "spc-2612281448080445"
---

A delayed refresh can replace a newly saved finding decision with an older badge even though the file contains the new decision.
