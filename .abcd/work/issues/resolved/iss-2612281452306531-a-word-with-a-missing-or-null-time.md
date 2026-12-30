---
schema_version: 1
id: "iss-2612281452306531"
slug: "a-word-with-a-missing-or-null-time"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability review, 27 December 2026, item 11"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/timeline_test.go"
remedy: "Retain the utterance and omit only words lacking valid times."
resolution: "Merge retains the utterance and genuine zero timestamps, omitting unusable alignments. Checked by `TestMergeOmitsUnalignedWords`."
impact: fix
related_intents: [itd-2612281445293471]
---

A word with a missing or null time appears at zero during merge.
