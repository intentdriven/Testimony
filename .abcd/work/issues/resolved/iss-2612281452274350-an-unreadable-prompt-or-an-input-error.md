---
schema_version: 1
id: "iss-2612281452274350"
slug: "an-unreadable-prompt-or-an-input-error"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Reliability review, 27 December 2026, item 3"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/review/review_test.go"
remedy: "Check prompt delivery and the entire response before acting."
resolution: "Review stops before saving a response to a failed prompt. Normal end of input remains a clean exit. Checked by `TestReviewDoesNotActOnFailedPrompts`, `TestReviewDistinguishesEOFAndReadFailure`."
impact: fix
related_intents: [itd-2612281445295177]
---

An unreadable prompt or an input error partway through an answer can still produce a verdict, test decision or reference decision.
