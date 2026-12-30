---
schema_version: 1
id: "iss-2612291026071893"
slug: "when-a-sample-creation-or-timeline-build"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Responsive browser and keyboard checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Restore an initiating keyboard control after failure only if focus would otherwise be on the page body."
resolution: "An immediate simulated failure preserves focus. A delayed failure reproduces the loss on both paths. Firefox verifies the active control before a successful retry."
impact: fix
resolved_by:
  intent: "itd-2612290948225168"
  spec: "spc-2612290949110170"
---

When a sample creation or timeline build fails after the browser draws the disabled state, the retry action loses keyboard focus.
