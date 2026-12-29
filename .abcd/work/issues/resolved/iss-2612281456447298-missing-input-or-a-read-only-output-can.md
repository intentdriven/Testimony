---
schema_version: 1
id: "iss-2612281456447298"
slug: "missing-input-or-a-read-only-output-can"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/transcribe_test.go"
remedy: "Check recording and output availability before expensive work."
resolution: "Check recording and output availability before expensive work. Covered by `TestRunDiagnosesRecordingBeforeEngineSetup`, `TestExternalRecordingChecksDestinationsBeforeProbing`, `TestStagedTranscriptionRespectsReadOnlyTranscript`."
impact: fix
related_intents: [itd-2612281445280803]
---

Missing input or a read-only output can be diagnosed after probing or conversion.
