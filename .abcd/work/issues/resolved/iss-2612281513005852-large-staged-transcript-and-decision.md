---
schema_version: 1
id: "iss-2612281513005852"
slug: "large-staged-transcript-and-decision"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "First-run performance review, 27 December 2026, additional measurements"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/session/session.go"
remedy: "Choose a larger buffer for long streams on both publication paths."
resolution: "WriteJSONL and CommitRecords share recordBuffer. The first-run review measures 128 destination writes falling to eight for 512 KiB."
impact: fix
related_intents: [itd-2612281445307644]
---

Large staged transcript and decision files flush in many small writes.
