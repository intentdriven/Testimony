---
schema_version: 1
id: "iss-2612281456504881"
slug: "a-failed-session-stream-rewrite-can"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/session/session_test.go"
remedy: "Stage the full output and publish the snapshot in one replacement."
resolution: "Stage the full output and publish the snapshot in one replacement. Covered by `TestWriteJSONLReplacesSnapshot`."
impact: fix
related_intents: [itd-2612281445280803]
---

A failed session stream rewrite can expose a partial file to existing readers.
