---
schema_version: 1
id: "iss-2612281457576136"
slug: "an-empty-cli-timeline-can-obscure-an"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Installation and local interface review, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/speech_test.go"
remedy: "Check for audio independently of an empty timeline and merge after success."
resolution: "TestTranscribeAudioAfterEmptyCLIMerge exercises a command-line session through the browser."
impact: fix
related_intents: [itd-2612281446379226]
---

An empty CLI timeline can obscure an available audio transcription step.
