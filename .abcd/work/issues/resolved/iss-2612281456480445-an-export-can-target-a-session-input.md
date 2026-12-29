---
schema_version: 1
id: "iss-2612281456480445"
slug: "an-export-can-target-a-session-input"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/cli_test.go"
remedy: "Reserve all session evidence names and allow unrelated long output filenames."
resolution: "Reserve all session evidence names and allow unrelated long output filenames. Covered by `TestDocumentOutputPreservesSessionFiles`, `TestDocumentOutputWithLongFilename`."
impact: fix
related_intents: [itd-2612281445295177]
---

An export can target a session input, even before that input exists.
