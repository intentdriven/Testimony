---
schema_version: 1
id: "iss-2612281457584887"
slug: "rendering-a-hidden-canvas-draws-every"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Installation and local interface review, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets"
remedy: "Wait for a non-zero canvas width before drawing the timeline."
resolution: "The 30,000-event trial records one visible tick per event and removes 30,000 zero-width draws."
impact: fix
related_intents: [itd-2612281446379396]
---

Rendering a hidden canvas draws every event twice on a large timeline.
