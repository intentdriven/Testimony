---
schema_version: 1
id: "iss-2612281456499481"
slug: "the-model-request-can-describe-fields-or"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/analyze/analyze_test.go"
remedy: "Check the request contract against accepted fields, evidence and proposal defaults."
resolution: "Check the request contract against accepted fields, evidence and proposal defaults. Covered by `TestAnalysisInstructionsMatchIngest`, `TestMappingInstructionsMatchIngest`, `TestEmitResolvesTheStatusContradiction`."
impact: fix
related_intents: [itd-2612281445295177]
---

The model request can describe fields or status values the corresponding ingest refuses.
