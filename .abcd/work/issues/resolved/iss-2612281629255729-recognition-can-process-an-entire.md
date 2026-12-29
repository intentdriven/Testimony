---
schema_version: 1
id: "iss-2612281629255729"
slug: "recognition-can-process-an-entire"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/transcribe.go"
remedy: "Check the unmerged interaction file on the existing preflight path before starting recognition."
resolution: "TestNewTranscriptChecksUnmergedEventsBeforeRecognition refuses the invalid inputs with zero engine launches. The extra check runs only on events without a timeline."
impact: fix
resolved_by:
  intent: "itd-2612281446379226"
  spec: "spc-2612281448072828"
---

Recognition can process an entire recording before an unmerged click with a missing timestamp prevents publication.
