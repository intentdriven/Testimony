---
schema_version: 1
id: "iss-2612291534473882"
slug: "the-local-storage-indicator-sits-in-the"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Keep a single green local storage pill with the date and participant under the session title."
resolution: "The session header displays the green local indicator by the date. Browser checks confirm that the label stays visible when the library is hidden."
impact: fix
resolved_by:
  intent: "itd-2612291337481837"
  spec: "spc-2612291338213868"
---

The local storage indicator sits in the lower corner of the library, outside the reading area and hidden on narrow screens.
