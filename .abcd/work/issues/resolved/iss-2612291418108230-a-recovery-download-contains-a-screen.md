---
schema_version: 1
id: "iss-2612291418108230"
slug: "a-recovery-download-contains-a-screen"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/capture.js"
remedy: "Offer an optional screen recording alongside audio and keep the original microphone offset when specified."
resolution: "Import accepts the recovered WebM or MP4 with its WAV. Browser checks recover the requested frame alongside narration with a signed offset."
impact: fix
resolved_by:
  intent: "itd-2612291347570955"
  spec: "spc-2612291347588394"
---

A recovery download contains a screen recording and a WAV, but the import dialogue cannot attach the video to its narration.
