---
schema_version: 1
id: "iss-2612281456451959"
slug: "automatic-device-selection-can-pick-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/transcribe_test.go"
remedy: "Respect hidden devices and keep an explicit selection independent of discovery."
resolution: "Respect hidden devices and keep an explicit selection independent of discovery. Covered by `TestWhisperXAutoHonorsHiddenGPUs`, `TestComputeProbesOnlyForAutoDevice`."
impact: fix
related_intents: [itd-2612281445280803]
---

Automatic device selection can pick a GPU hidden by the operator.
