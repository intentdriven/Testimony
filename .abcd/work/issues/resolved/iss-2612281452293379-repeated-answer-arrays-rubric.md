---
schema_version: 1
id: "iss-2612281452293379"
slug: "repeated-answer-arrays-rubric"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Reliability review, 27 December 2026, item 6"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/cli_test.go"
remedy: "Reject ambiguous answer and rubric fields before publishing any proposal."
resolution: "All three ingest commands refuse ambiguous answers before replacing prior data. A rubric remains optional. Checked by `TestIngestRefusesAmbiguousAnswer`, `TestIngestRefusesRepeatedRecordFields`."
impact: fix
related_intents: [itd-2612281445295177]
---

Repeated answer arrays, rubric declarations, record IDs or nested selectors can erase earlier values. Empty and null rubrics pass as omitted versions.
