---
schema_version: 1
id: "iss-2612300124302624"
slug: "when-many-mapped-findings-share-an"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/coderefs/render.go"
remedy: "Resolve evidence times against speech and events once. Limit the per-finding step spans to events, preserving chronological order and the finding cutoff."
resolution: "Use event-only windows after resolving citation bounds. The CLI emits the same bytes across four paired cases. With 900 findings, 52,000 rows and four clicks, the median of nine pairs falls from 69.16 ms to 43.57 ms."
impact: fix
---

When many mapped findings share an utterance, each issue walks the entire speech span although only events become steps. With 900 findings and 52,000 speech rows this reaches 46.8 million visits.
