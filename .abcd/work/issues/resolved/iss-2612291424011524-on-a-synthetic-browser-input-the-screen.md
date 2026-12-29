---
schema_version: 1
id: "iss-2612291424011524"
slug: "on-a-synthetic-browser-input-the-screen"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/capture.js"
remedy: "Wait for an advancing microphone clock before starting the shared timer and recording, and keep the pending request cancellable."
resolution: "Capture waits for the audio clock to advance. With a synthetic 420 ms stall the saved sound and click are 6 ms apart. A stalled device releases both streams without creating a session."
impact: fix
resolved_by:
  intent: "itd-2612291347570955"
  spec: "spc-2612291347588394"
---

On a synthetic browser input the screen clock starts about 0.4 seconds before the audio clock. An audible marker lands around 3.70 seconds for a click at 4.10 seconds.
