---
schema_version: 1
id: "iss-2612281629276921"
slug: "a-failed-session-refresh-after"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Allow the active study to leave the busy state when the cancellation refresh fails."
resolution: "The cancellation browser trial with a failed refresh starts a subsequent recognition request successfully."
impact: fix
resolved_by:
  intent: "itd-2612281446379226"
  spec: "spc-2612281448072828"
---

A failed session refresh after cancelling local recognition leaves a permanent busy state with an unusable Cancel button.
