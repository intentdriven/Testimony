---
schema_version: 1
id: "iss-2612300016517148"
slug: "a-terminal-record-containing-only-ansi"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cast/coalesce.go"
remedy: "Decide visibility using the same terminal formatting rules as the player. Keep the raw text for real events and reject empty-only imports."
resolution: "The coalescer discards rows with no visible output after terminal formatting, control and space handling. Regression coverage preserves visible text and the original byte content of retained events."
impact: fix
---

A terminal record containing only ANSI formatting produces an empty action in the merged timeline.
