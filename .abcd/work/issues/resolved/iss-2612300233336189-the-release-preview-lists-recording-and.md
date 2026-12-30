---
schema_version: 1
id: "iss-2612300233336189"
slug: "the-release-preview-lists-recording-and"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/shipped/itd-1-record-command.md"
remedy: "Record the actual release on both intents so the preview excludes the historical additions."
resolution: "Both historical intents name v0.2.0 in shipped_in. The tag is an ancestor of v0.4.0 and its CLI dispatches both commands. The record check verifies the first release against the tag."
impact: internal
---

The release preview lists recording and findings as new capabilities. Both commands ship in the v0.2.0 tag.
