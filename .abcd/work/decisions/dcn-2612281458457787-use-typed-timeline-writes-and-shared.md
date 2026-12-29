---
id: dcn-2612281458457787
slug: use-typed-timeline-writes-and-shared
date: 2026-12-28
door: two-way
risk: low
reverse: "Reinstate the simpler encoder on any toolchain where the paired output or timing check fails."
files: ["internal/timeline/size.go", "internal/session/jsonl_v1.go", "internal/session/jsonl_v2.go", ".abcd/development/research/2026-12-27-performance-review.md"]
---
2026-12-28 — Use typed timeline writes and shared evidence windows while keeping exchanged payloads readable. Preserve the separate standard library JSON paths and compare output as well as allocation counts on each workload.
