---
schema_version: 1
id: "iss-2612281457572752"
slug: "a-review-from-an-older-browser-tab-can"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Installation and local interface review, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/library_test.go"
remedy: "Check the displayed revision before appending."
resolution: "TestReviewCurrentEvidence verifies that the older action cannot replace the latest verdict."
impact: fix
related_intents: [itd-2612281446379396]
---

A review from an older browser tab can apply to evidence that has changed.
