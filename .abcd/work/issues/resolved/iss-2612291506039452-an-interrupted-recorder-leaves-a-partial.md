---
schema_version: 1
id: "iss-2612291506039452"
slug: "an-interrupted-recorder-leaves-a-partial"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/capture.js"
remedy: "Keep the available download visible, name the save action accurately and ask before closing the only copy. A cancelled or unsuccessful save must keep both media recoverable."
resolution: "Saving only audio requires confirmation on every attempt when a partial video remains. Cancel keeps the recovery link and the acceptance test verifies the downloaded clip."
impact: fix
resolved_by:
  intent: "itd-2612291347570955"
  spec: "spc-2612291347588394"
---

An interrupted recorder leaves a partial video outside the session. Saving the audio could dismiss the recovery link without warning, especially on a retry after a failed save.
