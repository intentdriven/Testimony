---
schema_version: 1
id: "iss-2612291428249861"
slug: "a-sidebar-transition-draws-480-240-event"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/timeline.js"
remedy: "Paint each visible pixel position once and avoid painting a full-size canvas on every intermediate sidebar width."
resolution: "Dense events share one mark per device pixel. The browser resizes the timeline with the sidebar and redraws at the final width. In the 20,000-event comparison the moving sidebar draws 878 marks."
impact: fix
resolved_by:
  intent: "itd-2612290948225168"
  spec: "spc-2612290949110170"
---

A sidebar transition draws 480,240 event ticks in a study with about 20,000 events. Many events share the same pixels.
