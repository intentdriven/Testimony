---
schema_version: 1
id: "iss-2612281456406113"
slug: "missing-review-records-can-send-an"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/review/review_test.go"
remedy: "Show complete ingest instructions and distinguish corrections by ID from unreviewed items."
resolution: "Show complete ingest instructions and distinguish corrections by ID from unreviewed items. Covered by `TestMissingRecordsShowCompleteIngestCommand`, `TestNoPendingDraftWork`, `TestNoPendingMappingWork`."
impact: fix
related_intents: [itd-2612281445272390]
---

Missing review records can send an operator back to an empty queue.
