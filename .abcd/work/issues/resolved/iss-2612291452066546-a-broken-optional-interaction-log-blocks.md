---
schema_version: 1
id: "iss-2612291452066546"
slug: "a-broken-optional-interaction-log-blocks"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/capture.js"
remedy: "Let the operator detach the bad file from the form, restore keyboard focus to its chooser and keep the recorded bytes available for a retry."
resolution: "Every optional attachment can be removed without losing the recording. The browser clears the file, updates dependent fields and returns keyboard focus to the chooser before the operator saves the original media."
impact: fix
resolved_by:
  intent: "itd-2612291347570955"
  spec: "spc-2612291347588394"
---

A broken optional interaction log blocks saving the captured microphone and screen. The native file picker may retain a bad selection after cancellation.
