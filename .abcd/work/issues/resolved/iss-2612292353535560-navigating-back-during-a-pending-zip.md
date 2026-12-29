---
schema_version: 1
id: "iss-2612292353535560"
slug: "navigating-back-during-a-pending-zip"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/export.js"
remedy: "Tie the export dialog and its pending reads to the current session. Close and cancel them on navigation, including browser history."
resolution: "Export closes on navigation and cancels pending preview and preflight reads. The Firefox regression holds a completed ZIP preflight through Back and verifies there is no download."
impact: fix
---

Navigating back during a pending ZIP preflight leaves the previous session in the dialog and starts a private download after switching away.
