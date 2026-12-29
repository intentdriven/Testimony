---
schema_version: 1
id: "iss-2612291534478869"
slug: "playback-restarts-behind-a-narrated"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/timeline.js"
remedy: "Pause the timeline again when the video opens and check both clocks in a browser."
resolution: "Pause the timeline on opening the screen player even if playback restarted during the asynchronous module load. The browser check exercises both actions in one turn and checks the playhead behind the dialog."
impact: fix
resolved_by:
  intent: "itd-2612291347570955"
  spec: "spc-2612291347588394"
---

Playback restarts behind a narrated replay if Play is pressed while the first video module loads. Both voices can sound at once.
