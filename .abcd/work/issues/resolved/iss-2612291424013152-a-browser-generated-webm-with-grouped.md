---
schema_version: 1
id: "iss-2612291424013152"
slug: "a-browser-generated-webm-with-grouped"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/webm.js"
remedy: "Account for keyframes in grouped blocks and verify the stored offsets against recordings from both browser engines."
resolution: "Reading grouped blocks and skipping dependent frames creates a seek index for both opaque and transparent streams. An independent browser shows the correct state at four forward and backward seeks."
impact: fix
resolved_by:
  intent: "itd-2612291347570955"
  spec: "spc-2612291347588394"
---

A browser-generated WebM with grouped video and alpha frames keeps an unknown duration. The resulting replay cannot bound its clip on the local timeline.
