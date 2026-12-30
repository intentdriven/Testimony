---
id: dcn-2612281746243966
slug: keep-event-numbering-tied-to-the
date: 2026-12-28
door: two-way
risk: low
reverse: "Restore the full stable sort for unordered inputs and compare the resulting event IDs and tie order."
files: ["internal/timeline/timeline.go", "internal/timeline/performance_test.go"]
---
2026-12-28 — Keep event numbering tied to the interaction file. When imported records span earlier times, sort only their source positions and generate each requested timeline row on demand. Speech wins ties and ordered inputs need no index.
