---
schema_version: 1
id: "iss-2612281721123133"
slug: "a-repeated-words-field-can-shorten-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/timeline.go"
remedy: "Clear every retained word slot when decoding the next row. Drop buffers that are too large for the next short utterances."
resolution: "The two-row CLI merge keeps the full text and only the timed word Click. TestMergeShortenedWordsCannotTimeNextUtterance fails before the change and passes with both JSON decoders after it."
impact: fix
resolved_by:
  intent: "itd-2612281445293471"
  spec: "spc-2612281448055451"
---

A repeated words field can shorten a transcript array and give the next utterance an invented word time. A two-row merge assigns the untimed word here the time of a word in the previous row.
