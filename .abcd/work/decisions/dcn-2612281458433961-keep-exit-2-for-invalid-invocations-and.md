---
id: dcn-2612281458433961
slug: keep-exit-2-for-invalid-invocations-and
date: 2026-12-28
door: two-way
risk: low
reverse: "Restore the prior guidance only alongside the matching command-contract tests."
files: ["cmd/testimony/main.go", "internal/cli/cli.go"]
---
2026-12-28 — Keep exit 2 for invalid invocations and exit 1 for incomplete operations, including failed delivery after a save. A saved-output diagnostic names work that survives. Keep a caller’s executable and shell arguments usable in the next command.
