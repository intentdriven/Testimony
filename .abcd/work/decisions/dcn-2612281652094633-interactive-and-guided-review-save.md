---
id: dcn-2612281652094633
slug: interactive-and-guided-review-save
date: 2026-12-28
door: two-way
risk: low
reverse: "Keep ID-based corrections and require the operator to reload the queue after a conflict."
files: ["internal/session/records.go", "internal/review/review.go", "internal/drafttests/review.go", "internal/coderefs/review.go"]
---
2026-12-28 — Interactive and guided review save decisions only for items still pending when the writer obtains the lock. Correcting a verdict uses an explicit record ID. A draft or reference with an identified session must match the active manifest.
