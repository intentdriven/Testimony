---
id: dcn-2612281533064499
slug: preserve-imported-speech-ids-during
date: 2026-12-28
door: two-way
risk: low
reverse: "Reconsider ID rules across ingestion, requests and schemas together before accepting a broader format."
files: ["internal/analyze/validate.go", "docs/reference/cli.md"]
---
2026-12-28 — Preserve imported speech IDs during merge. When analysis finds the quote under a foreign ID, name that ID and explain how to restore the spoken anchor contract. Silent renumbering would invalidate existing citations.
