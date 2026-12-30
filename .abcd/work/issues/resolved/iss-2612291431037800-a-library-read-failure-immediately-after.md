---
schema_version: 1
id: "iss-2612291431037800"
slug: "a-library-read-failure-immediately-after"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Try the saved identifier directly and tell the operator the save succeeded. Keep any newer navigation intact."
resolution: "The successful response provides an identifier for a direct read when the list is unavailable. The browser indicates a saved session and a manual refresh restores the list."
impact: fix
resolved_by:
  intent: "itd-2612281446377500"
  spec: "spc-2612281448078386"
---

A library read failure immediately after a successful import leaves the operator on the welcome screen, although the session is on disk.
