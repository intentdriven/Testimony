---
schema_version: 1
id: "iss-2612281452273485"
slug: "a-reader-can-see-two-revisions-of-one"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Reliability review, 27 December 2026, item 2"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/session/records_test.go"
remedy: "Reopen a replaced path under the current lock and give readers a stable snapshot."
resolution: "An open reader retains its snapshot. Both writers check the locked file against the current path before inspecting decisions. Checked by `TestCommitRecordsPreservesOpenReaderSnapshot`, `TestRecordWritersReopenAfterWaitingForReplacement`."
impact: fix
related_intents: [itd-2612281445295177]
---

A reader can see two revisions of one answer. A waiting writer can check an obsolete file after replacement and append to the wrong copy.
