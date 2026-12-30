---
schema_version: 1
id: "iss-2612281456412883"
slug: "the-session-origin-can-include-time"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/record/record_test.go"
remedy: "Finish discovery before creating the shared session clock."
resolution: "Finish discovery before creating the shared session clock. Covered by `TestRunProbesBeforeStartingSessionClock`."
impact: fix
related_intents: [itd-2612281445280911]
---

The session origin can include time spent waiting for the device probe.
