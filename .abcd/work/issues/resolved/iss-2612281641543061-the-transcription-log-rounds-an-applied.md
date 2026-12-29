---
schema_version: 1
id: "iss-2612281641543061"
slug: "the-transcription-log-rounds-an-applied"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/transcribe.go"
remedy: "Show the signed correction at full precision, retaining the two decimal places familiar from ordinary offsets."
resolution: "TestRunReportsExactOffsetOnFirstUseAndReplay checks both paths through the production transcribe runner."
impact: fix
resolved_by:
  intent: "itd-2612281445293471"
  spec: "spc-2612281448055451"
---

The transcription log rounds an applied offset of -0.00475 seconds to -0.00 on the first run and in the saved-offset description on replay.
