---
schema_version: 1
id: "iss-2612281527212888"
slug: "a-transcript-that-fits-on-disk-can"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Terminal implementation and independent verification, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/status_test.go"
remedy: "Run the existing combined budget check on the validated streams before recommending merge."
resolution: "TestStatusChecksMergedSize demonstrates a transcript whose timeline row is one byte over the limit. The check calls the same size calculation as import and transcription."
impact: fix
related_intents: [itd-2612281446385526]
---

A transcript that fits on disk can exceed the line or file limit when wrapped for the timeline. Status can still recommend merge.
