---
schema_version: 1
id: "iss-2612281457592585"
slug: "a-timeline-row-with-an-incomplete"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Installation and local interface review, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/library_test.go"
remedy: "Render the row with an empty payload while preserving its timing."
resolution: "TestIncompleteTimelinePayloadRendersAnEmptyEntry covers the exchanged row."
impact: fix
related_intents: [itd-2612281446379396]
---

A timeline row with an incomplete payload can interrupt playback and search.
