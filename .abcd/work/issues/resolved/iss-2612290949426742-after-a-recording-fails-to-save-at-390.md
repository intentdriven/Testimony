---
schema_version: 1
id: "iss-2612290949426742"
slug: "after-a-recording-fails-to-save-at-390"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Narrow and enlarged browser layout comparison, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.css"
remedy: "Keep the recovery download fully readable and operable beside or above the retry action, including at larger text sizes."
resolution: "After a simulated interruption the recovery action has its own row on narrow screens. Firefox downloads a WAV that matches the recording after retry byte for byte. At 320 pixels and double text, Download WAV and Save session both stay in view."
impact: fix
resolved_by:
  intent: "itd-2612290948225168"
  spec: "spc-2612290949110170"
---

After a recording fails to save at 390 pixels the Download WAV label takes 81 pixels in a 67-pixel link and crowds the save button.
