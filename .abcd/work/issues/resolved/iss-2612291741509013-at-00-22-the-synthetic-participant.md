---
schema_version: 1
id: "iss-2612291741509013"
slug: "at-00-22-the-synthetic-participant"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "examples/sample-media/audio.wav"
remedy: "Use the same closed-mouth hesitation in both recordings and preserve the following speech and click times."
resolution: "Reused the closed-mouth sound from the same synthetic take and updated the transcript and clip captions. The local speech check hears Hmm. All other speech and the screen timings are unchanged."
impact: fix
resolved_by:
  intent: "itd-2612291521091125"
  spec: "spc-2612291521498808"
---

At 00:22 the synthetic participant pronounces the hesitation as the word Hum in both the offline sample and the landing page.
