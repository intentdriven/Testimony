---
schema_version: 1
id: "iss-2612281527212864"
slug: "a-partial-transcript-or-interaction"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Terminal implementation and independent verification, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/status_test.go"
remedy: "Use the timeline reader to check actual inputs and the recording offset before suggesting work."
resolution: "TestStatusChecksInputsBeforeSuggestingMerge and TestStatusRejectsConflictingMergeIDs reject damaged inputs without publishing a timeline."
impact: fix
related_intents: [itd-2612281446385526]
---

A partial transcript or interaction stream can trigger an unusable merge suggestion despite a missing timestamp, invalid record or colliding ID.
