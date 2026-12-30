---
schema_version: 1
id: "iss-2612281513064830"
slug: "a-browser-project-with-an-unrelated"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Independent comparison of local changes, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/status_test.go"
remedy: "Show the start view outside a session and report an unreadable session explicitly."
resolution: "TestBareTerminalChoosesCurrentSessionOnly distinguishes an absent, foreign, broken or valid manifest without creating files."
impact: fix
related_intents: [itd-2612281446385526]
---

A browser project with an unrelated manifest opens a session error on bare invocation.
