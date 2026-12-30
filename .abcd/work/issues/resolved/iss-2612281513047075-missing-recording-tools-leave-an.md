---
schema_version: 1
id: "iss-2612281513047075"
slug: "missing-recording-tools-leave-an"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Independent comparison of local changes, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/record/record_test.go"
remedy: "Identify the missing executable and the optional local setup route."
resolution: "TestRunMissingFFmpegExplainsLocalSetup exercises the command with an empty executable search path."
impact: fix
related_intents: [itd-2612281445280911]
---

Missing recording tools leave an operator without Homebrew unsure how to proceed.
