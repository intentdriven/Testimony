---
id: dcn-2612281458459299
slug: keep-the-three-review-queues-on-one
date: 2026-12-28
door: two-way
risk: low
reverse: "Use another append implementation only after the same contention and re-ingest fixtures pass."
files: ["internal/session/records.go", "internal/session/prompt.go", "internal/session/answer.go"]
---
2026-12-28 — Keep the three review queues on one append contract. Recheck both the locked file and the actual proposal, commit checked bytes only once and confirm a human decision only after persistence. Preserve ADR 0001.
