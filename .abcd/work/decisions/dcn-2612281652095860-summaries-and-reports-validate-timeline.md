---
id: dcn-2612281652095860
slug: summaries-and-reports-validate-timeline
date: 2026-12-28
door: two-way
risk: low
reverse: "Use the full timeline and materialised merge result with the same diagnostics and tie ordering."
files: ["internal/timeline/timeline.go", "internal/session/session.go", "internal/report/report.go", "internal/analyze/ingest.go"]
---
2026-12-28 — Summaries and reports validate timeline rows in file order without retaining each JSON payload. Publishing and comparing ordered evidence use one chronological traversal. Only unordered inputs need the full sorted output in memory.
