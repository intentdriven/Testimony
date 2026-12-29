---
schema_version: 1
id: "iss-2612291541188682"
slug: "playback-after-jump-advances-immediately"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/timeline.js"
remedy: "Pause a running timeline when jumping to a selected action."
resolution: "An explicit jump stops playback and focuses the original event before the next clock tick. The regression uses two events at the same time on different pages under a speech filter."
impact: fix
resolved_by:
  intent: "itd-2612291347570955"
  spec: "spc-2612291347588394"
---

Playback after Jump advances immediately to another action with the same timestamp on the next page and removes focus from the chosen target.
