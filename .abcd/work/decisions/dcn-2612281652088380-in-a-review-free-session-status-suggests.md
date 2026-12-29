---
id: dcn-2612281652088380
slug: in-a-review-free-session-status-suggests
date: 2026-12-28
door: two-way
risk: low
reverse: "Return to advising report for every non-empty timeline and document the manual freshness check."
files: ["internal/cli/status.go", "internal/timeline/timeline.go"]
---
2026-12-28 — In a review-free session, status suggests a manual merge only when newer speech or interactions differ from the saved timeline. Timestamps limit the comparison and have no authority to replace evidence. The reviewer decides when to merge.
