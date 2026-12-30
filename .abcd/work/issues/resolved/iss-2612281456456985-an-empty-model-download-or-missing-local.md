---
schema_version: 1
id: "iss-2612281456456985"
slug: "an-empty-model-download-or-missing-local"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/transcribe_test.go"
remedy: "Reject empty local files and provide targeted installation advice for missing speech tools."
resolution: "Reject empty local files and provide targeted installation advice for missing speech tools. Covered by `TestResolveModelDiagnosesLocalFile`, `TestResolveModelIgnoresEmptyDownload`, `TestMissingTranscriptionToolsExplainSetup`."
impact: fix
related_intents: [itd-2612281445280803]
---

An empty model download or missing local file gives an unusable transcription choice.
