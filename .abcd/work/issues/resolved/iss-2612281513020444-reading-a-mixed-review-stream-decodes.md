---
schema_version: 1
id: "iss-2612281513020444"
slug: "reading-a-mixed-review-stream-decodes"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "First-run performance review, 27 December 2026, additional measurements"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/review/performance_test.go"
remedy: "Read only the selected proposal or decision fields for all three record families."
resolution: "TestReviewReadsOnlyFieldsOfSelectedRecord and BenchmarkReviewRecords cover the record families. The draft workload uses 1,222,785 bytes in the first-run review."
impact: fix
related_intents: [itd-2612281445307644]
---

Reading a mixed review stream decodes fields belonging to unrelated record types.
