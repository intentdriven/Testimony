---
schema_version: 1
id: "iss-2612281456459042"
slug: "a-reversed-segment-or-blank-speaker"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/transcribe_test.go"
remedy: "Clamp an inverted duration and supply the default speaker where necessary."
resolution: "Clamp an inverted duration and supply the default speaker where necessary. Covered by `TestMapSegmentsNormalizesInvertedSpanAndBlankSpeaker`."
impact: fix
related_intents: [itd-2612281445293471]
---

A reversed segment or blank speaker produces inconsistent speech entries.
