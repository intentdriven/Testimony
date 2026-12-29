---
schema_version: 1
id: "iss-2612281457577104"
slug: "the-local-recognition-queue-lacks-a"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Installation and local interface review, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/speech_test.go"
remedy: "Hold a running job while issuing a second request for another session."
resolution: "TestBusyTranscriptionRefusesAnotherSession checks the busy response and later availability."
impact: fix
related_intents: [itd-2612281446379226]
---

The local recognition queue lacks a direct check for two active requests.
