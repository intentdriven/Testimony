---
schema_version: 1
id: "iss-2612291534477605"
slug: "with-no-recordings-play-advances-the"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/timeline.js"
remedy: "Identify available media, cross out missing sources, explain silent Play and preserve timeline controls for text-only sessions."
resolution: "The player describes each source and missing source, and pairs Silent replay with an explanation of Play. Browser checks cover neither source, each alone and both together."
impact: fix
resolved_by:
  intent: "itd-2612291521091125"
  spec: "spc-2612291521498808"
---

With no recordings, Play advances the session in silence. A user has no way to distinguish missing audio or video from a broken player.
