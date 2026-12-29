---
schema_version: 1
id: "iss-2612281456386385"
slug: "a-missing-timeline-and-a-corrupt"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/getting_started_test.go"
remedy: "Give the runnable merge command only when the input is missing."
resolution: "Give the runnable merge command only when the input is missing. Covered by `TestReportMissingTimelineGivesRunnableHint`, `TestMergeHintForMissingTimelineOnly`."
impact: fix
related_intents: [itd-2612281445272390]
---

A missing timeline and a corrupt timeline can lead to the same unhelpful instruction.
