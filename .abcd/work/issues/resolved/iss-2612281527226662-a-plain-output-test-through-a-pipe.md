---
schema_version: 1
id: "iss-2612281527226662"
slug: "a-plain-output-test-through-a-pipe"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Terminal implementation and independent verification, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/status_test.go"
remedy: "Cover enabled colour, the explicit flag, the environment, a dumb terminal and redirection independently."
resolution: "TestStatusColorRequiresAnEnabledTerminal fails when the flag is ignored. A terminal trial also checks the installed invocation with colour enabled and disabled."
impact: fix
related_intents: [itd-2612281446385526]
---

A plain output test through a pipe cannot detect a broken colour opt-out on a real terminal.
