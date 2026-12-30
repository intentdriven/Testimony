---
schema_version: 1
id: "iss-2612301254588606"
slug: "findings-verdicts-and-captured-clicks"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Release preparation for v0.5.0: changes listed in the changelog without a record"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/session/session.go"
remedy: "Check the size of the resulting file before writing."
resolution: "analyze -ingest and review refuse a write that would pass 16 MiB. The capture page refuses a click with status 413 when the click file, one line or the merged timeline would pass its limit."
impact: fix
---

Findings, verdicts and captured clicks can grow a session file past the size its own reader accepts, which makes the session unreadable.
