---
schema_version: 1
id: "iss-2612281452287524"
slug: "a-failed-confirmation-obscures-whether-a"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Reliability review, 27 December 2026, item 4"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/review/review_test.go"
remedy: "Acknowledge only persisted decisions and say when the confirmation itself fails."
resolution: "Confirmation follows the append. An output error identifies the saved decision without asking the reviewer to submit it again. Checked by `TestReviewReportsSavedDecisionWhenConfirmationFails`, `TestUnchangedEditDoesNotClaimSuccessBeforeAppend`."
impact: fix
related_intents: [itd-2612281445295177]
---

A failed confirmation obscures whether a decision is saved. An unchanged edit can announce acceptance before an append fails.
