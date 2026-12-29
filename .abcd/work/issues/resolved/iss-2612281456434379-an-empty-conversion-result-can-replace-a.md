---
schema_version: 1
id: "iss-2612281456434379"
slug: "an-empty-conversion-result-can-replace-a"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/transcribe_test.go"
remedy: "Reject an empty converted file before publishing it."
resolution: "Reject an empty converted file before publishing it. Covered by `TestEmptyConversionDoesNotReplaceSession`."
impact: fix
related_intents: [itd-2612281445280803]
---

An empty conversion result can replace a valid recording.
