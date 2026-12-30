---
id: dcn-2612292334363893
slug: bound-model-requests-and-issue-drafts-at
date: 2026-12-29
door: two-way
risk: low
reverse: "Review the evidence budget before adjusting the shared limit and the boundary tests."
files: ["internal/drafttests/window.go", "internal/coderefs/render.go"]
---
2026-12-29 — Bound model requests and issue drafts at 64 MiB. Refuse a larger document before writing, preserving the requested destination. A partial document would silently lose evidence and unbounded streaming could fill the disk.
