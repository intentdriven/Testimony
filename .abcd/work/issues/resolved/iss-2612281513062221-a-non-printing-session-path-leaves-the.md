---
schema_version: 1
id: "iss-2612281513062221"
slug: "a-non-printing-session-path-leaves-the"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Independent comparison of local changes, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/status_test.go"
remedy: "Quote the exact argument independently of the executable path."
resolution: "TestStatusCommandSurvivesUnprintablePaths runs the printed command through a shell and compares the exact executable and arguments."
impact: fix
related_intents: [itd-2612281446385526]
---

A non-printing session path leaves the suggested review command pointing to a placeholder.
