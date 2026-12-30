---
schema_version: 1
id: "iss-2612281456374343"
slug: "a-parent-component-after-a-directory"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/getting_started_test.go"
remedy: "Let the filesystem resolve the parent before deriving report and command paths."
resolution: "Let the filesystem resolve the parent before deriving report and command paths. Covered by `TestSampleParentThroughLink`, `TestCreateRespectsParentThroughLink`."
impact: fix
related_intents: [itd-2612281443293716]
---

A parent component after a directory link can move the sample to an unintended directory.
