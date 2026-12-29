---
schema_version: 1
id: "iss-2612281629263332"
slug: "refreshing-the-findings-form-while-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/findings.js"
remedy: "Apply the confirmed result to the active session even when the original form is no longer mounted."
resolution: "The delayed answer import check displays the accepted findings in a refreshed session."
impact: fix
resolved_by:
  intent: "itd-2612281446379396"
  spec: "spc-2612281448080445"
---

Refreshing the findings form while a successful answer import is pending can leave the replacement form empty.
