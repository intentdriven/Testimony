---
id: dcn-2612281533070196
slug: keep-the-terminal-summary-read-only
date: 2026-12-28
door: two-way
risk: low
reverse: "Leave the explicit commands in place if the summary is removed."
files: ["internal/cli/status.go", "internal/timeline/timeline.go"]
---
2026-12-28 — Keep the terminal summary read-only. Check the same input fields, clock, ID conflicts and merged size as the evidence pipeline before suggesting a merge. A file size alone cannot establish readiness.
