---
schema_version: 1
id: "iss-2612281458018739"
slug: "the-recorder-grace-period-can-start"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Independent intent comparison, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/record/record.go"
remedy: "Deliver all stop requests before starting the waits for finalisation."
related_intents: [itd-2612281445280911]
resolution: "The recorder dispatches each interrupt before releasing the grace-period waits. TestRunDelaysEscalationUntilBothRecordersReceiveInterrupt verifies the ordering and the recorder race tests pass."
impact: fix
resolved_by:
  intent: "itd-2612281445280911"
  spec: "spc-2612281448036625"
---

The recorder grace period can start before every child has received the stop signal.
