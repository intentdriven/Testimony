---
schema_version: 1
id: "iss-2612290943456840"
slug: "an-event-in-the-timeline-runs-the-action"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Browser evidence review and responsive interface checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/timeline.js"
remedy: "Assemble the name from the visible parts with spaces and recompute it on disclosure."
resolution: "The browser checks the sample input name, confirms the expanded route is present and confirms the route leaves the name on collapse, on desktop and phone."
impact: fix
resolved_by:
  intent: "itd-2612281446379396"
  spec: "spc-2612281448080445"
---

An event in the timeline runs the action, field and value together in its accessible name. Opening the event leaves its details out of that name.
