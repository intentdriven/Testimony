---
id: dcn-2612291811129070
slug: keep-the-terminal-faders-five-columns
date: 2026-12-29
door: two-way
risk: low
reverse: "Use a compact title for all four terminal views while retaining URL-first output for scripts."
files: ["internal/cli/terminal.go", "internal/cli/ui_terminal_test.go", "docs/reference/cli.md"]
---
2026-12-29 — Keep the terminal faders five columns wide. The start screen and open use three lines, help and status use one, and redirected output carries neither decoration nor colour.
