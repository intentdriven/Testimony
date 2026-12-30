---
schema_version: 1
id: "iss-2612290949428201"
slug: "the-transcript-and-interactions"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Narrow and enlarged browser layout comparison, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.css"
remedy: "Give interactive targets enough space for touch and visible keyboard focus. Check the recovery path and the normal workflow."
resolution: "The browser checks control bounds against a 44-pixel minimum across the welcome page, import disclosure, recording recovery, transport, library and verdicts, with enlarged text and a narrow window."
impact: fix
resolved_by:
  intent: "itd-2612290948225168"
  spec: "spc-2612290949110170"
---

The transcript and interactions disclosure in Import measures 19 pixels high. Playback and review controls on narrow screens also fall below the 44-pixel touch target.
