---
schema_version: 1
id: "iss-2612291018545980"
slug: "stopping-a-recording-removes-the-active"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Responsive browser and keyboard checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/capture.js"
remedy: "Transfer focus to the first available action after stopping or after an error. Keep the recovery download first."
resolution: "The recording fixture verifies focus on Save after stop and on Download WAV after a failed save. At double text both actions remain visible after the failure."
impact: fix
resolved_by:
  intent: "itd-2612290948225168"
  spec: "spc-2612290949110170"
---

Stopping a recording removes the active button. If saving fails, the new recovery action can be outside the visible area with no keyboard focus.
