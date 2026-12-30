---
schema_version: 1
id: "iss-2612281513054201"
slug: "a-trailing-newline-in-a-chosen"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Independent comparison of local changes, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Preserve the entire argument in both copyable commands, including trailing line breaks."
related_intents: [itd-2612281445248811]
resolution: "The installer renders non-printing line breaks with a POSIX printf expression that preserves trailing newlines. Relative and absolute directory fixtures check PATH, version and source commands in three shells."
impact: fix
resolved_by:
  intent: "itd-2612281445248811"
  spec: "spc-2612281448023186"
---

A trailing newline in a chosen installation directory disappears from the printed source and PATH commands.
