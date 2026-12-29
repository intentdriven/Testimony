---
schema_version: 1
id: "iss-2612291425395540"
slug: "a-recording-with-no-transcript-or"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Provide the agreed export options for a recording before transcription while preserving raw evidence and the unmerged state."
resolution: "Both export choices work as soon as recordings are saved. A recording-only report identifies the missing timeline and links to the files. The command-line report still requires a merge."
impact: fix
resolved_by:
  intent: "itd-2612291348207288"
  spec: "spc-2612291348204785"
---

A recording with no transcript or interaction log cannot be exported from the browser. This leaves an operator who has no local speech engine without a route to the saved files.
