---
schema_version: 1
id: "iss-2612292327105163"
slug: "a-small-json-answer-can-expand-into"
severity: "major"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/analyze/ingest.go"
remedy: "Stop decoding bare and wrapped answer arrays at the three-digit ID limit. Keep the file byte and trailing-data checks."
resolution: "The common decoder rejects a 1,001st row in bare and wrapped answers. The boundary tests and a CLI check confirm an existing file survives rejection."
impact: fix
---

A small JSON answer can expand into millions of separately allocated rows before validation, even though no schema can accept more than 1000 unique record IDs.
