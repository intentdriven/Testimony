---
schema_version: 1
id: "iss-2612281452188102"
slug: "unused-word-end-and-confidence-values"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 18"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/performance_test.go"
remedy: "Decode them as numbers and preserve type checks."
resolution: "The recorded comparison measures 58 → 0 additional allocations for 29 words. Evidence from `TestWhisperWordMetadataAllocation`."
impact: fix
related_intents: [itd-2612281445307644]
---

Unused word end and confidence values each allocate a pointer.
