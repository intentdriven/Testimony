---
schema_version: 1
id: "iss-2612281456415485"
slug: "a-failed-status-display-can-leave-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/record/status_test.go"
remedy: "Check the startup display before capture, finalise active children on later failures and preserve diagnostics."
resolution: "Check the startup display before capture, finalise active children on later failures and preserve diagnostics. Covered by `TestRunStartupStatusFailure`, `TestRunStatusFailureFinalizesCapture`, `TestAudioRosterWriteFailurePreventsCapture`."
impact: fix
related_intents: [itd-2612281445280911]
---

A failed status display can leave a recorder running without visible stop instructions.
