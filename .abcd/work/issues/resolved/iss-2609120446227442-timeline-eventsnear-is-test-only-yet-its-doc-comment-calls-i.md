---
schema_version: 1
id: "iss-2609120446227442"
slug: "timeline-eventsnear-is-test-only-yet-its-doc-comment-calls-i"
severity: "nitpick"
category: "observation"
source: "user-observation"
found_during: "bughunt-round-48"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/timeline.go"
related_intents: [itd-2612281445293471]
resolution: "WindowBounds supplies the same inclusive arithmetic to EventsNear and the production report join. The helper documents its narrower role and the report retains first-match ownership."
impact: internal
resolved_by:
  intent: "itd-2612281445293471"
  spec: "spc-2612281448055451"
---

timeline.EventsNear is test-only yet its doc comment calls it the documented statement of the join window, and it has drifted from report's real join (no used-event dedup) — drift risk, not a live bug
