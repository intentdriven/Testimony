---
schema_version: 1
id: "iss-2612291455280829"
slug: "on-the-small-speech-model-screen-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/setup.js"
remedy: "Place the action first in the command panel, align the visible lines and allow the status to take its own row on narrow screens."
resolution: "Copy command precedes lengthy command text. At 320 by 640 pixels the button starts at 381 px with the footer at 530 px. At double text size each status fits a separate row."
impact: fix
resolved_by:
  intent: "itd-2612291337481837"
  spec: "spc-2612291338213868"
---

On the small speech model screen the copy button starts below the sticky footer and the status words split at twice the text size.
