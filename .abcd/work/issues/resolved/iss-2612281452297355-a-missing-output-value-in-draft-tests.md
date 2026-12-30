---
schema_version: 1
id: "iss-2612281452297355"
slug: "a-missing-output-value-in-draft-tests"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Reliability review, 27 December 2026, item 7"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/cli_test.go"
remedy: "Reject a missing value before opening a document destination."
resolution: "A recognised flag in place of a value produces exit 2. Explicit `-out=-render` still names a literal file. Checked by `TestMissingValueDoesNotConsumeAnotherFlag`."
impact: fix
related_intents: [itd-2612281445272390]
---

A missing output value in `draft-tests -out -render` creates a file called `-render` containing the wrong document.
