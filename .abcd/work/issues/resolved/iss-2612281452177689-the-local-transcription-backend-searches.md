---
schema_version: 1
id: "iss-2612281452177689"
slug: "the-local-transcription-backend-searches"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 16"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/performance_test.go"
remedy: "Pass the resolved path to the process."
resolution: "The recorded comparison measures 2 searches → 1. Evidence from `TestWhisperCppReusesResolvedModel`."
impact: fix
related_intents: [itd-2612281445307644]
---

The local transcription backend searches the model cache again after conversion.
