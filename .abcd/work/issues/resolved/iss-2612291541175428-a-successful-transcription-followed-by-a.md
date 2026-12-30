---
schema_version: 1
id: "iss-2612291541175428"
slug: "a-successful-transcription-followed-by-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Keep the committed state independent of the availability of the engine."
resolution: "After a successful write the setup guide cannot replace Reload session with another transcription. A browser check verifies one write and a read on retry."
impact: fix
resolved_by:
  intent: "itd-2612291337481837"
  spec: "spc-2612291338213868"
---

A successful transcription followed by a lost refresh leaves only a read outstanding. A speech setup recheck can overwrite the retry with another Transcribe action.
