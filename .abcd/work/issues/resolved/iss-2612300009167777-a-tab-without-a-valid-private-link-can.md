---
schema_version: 1
id: "iss-2612300009167777"
slug: "a-tab-without-a-valid-private-link-can"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Keep the library controls inaccessible during startup and until the library authorizes the tab. Test recovery in place."
resolution: "A locked or opening workspace has no recording or import controls. Firefox covers unlocking in place. A separate Chromium profile checked the bare address, a copied session URL, and recovery through the private link."
impact: fix
---

A tab without a valid private link can open the drawer and begin a recording or import that cannot be saved.
