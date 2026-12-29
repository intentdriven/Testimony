---
schema_version: 1
id: "iss-2612291541192269"
slug: "a-return-to-the-welcome-screen-after"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Use the current library count to choose the first-visit heading."
resolution: "The first-session wording applies only to an empty library. The invitation remains on the welcome screen and the library has no sample shortcut."
impact: fix
resolved_by:
  intent: "itd-2612291337481837"
  spec: "spc-2612291338213868"
---

A return to the welcome screen after saving a session still describes the next session as the first.
