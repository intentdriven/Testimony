---
schema_version: 1
id: "iss-2612291431045035"
slug: "a-merge-that-succeeds-just-before-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Use a read-only Reload session action after a successful write when the old view remains on screen."
resolution: "A failed follow-up read leaves a focused Reload session control. Reopening the stored timeline sends no second merge."
impact: fix
resolved_by:
  intent: "itd-2612290948225168"
  spec: "spc-2612290949110170"
---

A merge that succeeds just before the detail request fails leaves Build timeline disabled and no keyboard retry.
