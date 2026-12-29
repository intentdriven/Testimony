---
schema_version: 1
id: "iss-2612281452170213"
slug: "device-selection-searches-for-gpu-tools"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 17"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/performance_test.go"
remedy: "Probe only for eligible automatic selection."
resolution: "The recorded comparison measures 1 probe → 0. Evidence from `TestComputeProbesOnlyForAutoDevice`."
impact: fix
related_intents: [itd-2612281445307644]
---

Device selection searches for GPU tools even for explicit devices and macOS.
