---
schema_version: 1
id: "iss-2612281457580092"
slug: "a-browser-verdict-can-reload-the-entire"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Installation and local interface review, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/library_test.go"
remedy: "Return only the updated findings and revision."
resolution: "TestReviewReturnsUpdatedFindingsWithoutReloadingTimeline checks the response. The 30,000-event trial measures a median 55.75 ms versus 0.25 ms for the local handler and JSON processing."
impact: fix
related_intents: [itd-2612281446379396]
---

A browser verdict can reload the entire timeline for one changed finding.
