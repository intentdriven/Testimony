---
schema_version: 1
id: "iss-2612281456494857"
slug: "the-source-preview-and-mapping-ingest"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/coderefs/review_test.go"
remedy: "Apply the same line-count semantics to preview and ingest."
resolution: "Apply the same line-count semantics to preview and ingest. Covered by `TestSnippetUsesIngestLineCount`."
impact: fix
related_intents: [itd-2612281445295177]
---

The source preview and mapping ingest count trailing blank lines differently.
