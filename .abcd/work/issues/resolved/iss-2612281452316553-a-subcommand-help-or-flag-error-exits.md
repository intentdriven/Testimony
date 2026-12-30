---
schema_version: 1
id: "iss-2612281452316553"
slug: "a-subcommand-help-or-flag-error-exits"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability review, 27 December 2026, item 13"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/cli_test.go"
remedy: "Return the parse status from the dispatcher and print one usage block."
resolution: "The dispatcher returns the requested status and prints one usage block. Checked by `TestRunReturnsFlagStatus`."
impact: fix
related_intents: [itd-2612281445272390]
---

A subcommand help or flag error exits the calling process.
