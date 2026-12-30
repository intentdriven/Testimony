---
schema_version: 1
id: "iss-2612281622474110"
slug: "a-delayed-timeline-build-completion"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Check the active session before handling a background merge completion."
resolution: "The delayed merge browser test opens a different study and keeps it selected through the end of the build."
impact: fix
resolved_by:
  intent: "itd-2612281446367122"
  spec: "spc-2612281448061205"
---

A delayed timeline build completion returns the browser to an earlier study after the reviewer opens another session.
