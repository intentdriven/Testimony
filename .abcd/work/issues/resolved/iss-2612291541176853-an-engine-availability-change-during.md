---
schema_version: 1
id: "iss-2612291541176853"
slug: "an-engine-availability-change-during"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Give the running job priority and restore the latest available action when it settles."
resolution: "The live job keeps its Cancel control through setup checks. Cancelling with no engine and no server connection restores and focuses Set up transcription."
impact: fix
resolved_by:
  intent: "itd-2612291337481837"
  spec: "spc-2612291338213868"
---

An engine availability change during transcription can hide the active progress and Cancel controls. A cancelled job can also re-offer an unavailable model when the session read fails.
