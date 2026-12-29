---
schema_version: 1
id: "iss-2612281456446058"
slug: "a-metadata-process-can-stall-offset"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/sink_test.go"
remedy: "Bound the duration, pipe drain and retained metadata of the probe."
resolution: "Bound the duration, pipe drain and retained metadata of the probe. Covered by `TestDeriveOffsetTimesOut`, `TestDeriveOffsetBoundsProbeOutput`."
impact: fix
related_intents: [itd-2612281445280803]
---

A metadata process can stall offset discovery or fill its output buffer.
