---
schema_version: 1
id: "iss-2612281456427518"
slug: "the-demo-instructions-can-make-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/demo/demo_test.go"
remedy: "Distinguish managed capture from optional external narration and preserve the session path."
resolution: "Distinguish managed capture from optional external narration and preserve the session path. Covered by `TestDemoInstructionsMakeVoiceOptional`, `TestLiveDemoWithoutMicrophoneNamesExternalRecorder`, `TestNextCommandsQuoteSessionDirectory`."
impact: fix
related_intents: [itd-2612281445280911]
---

The demo instructions can make a click-only session look as though it records speech.
