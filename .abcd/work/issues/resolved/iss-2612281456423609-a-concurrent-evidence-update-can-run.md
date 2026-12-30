---
schema_version: 1
id: "iss-2612281456423609"
slug: "a-concurrent-evidence-update-can-run"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/cli_test.go"
remedy: "Claim the session directory for the full operation and refuse overlapping writers."
resolution: "Claim the session directory for the full operation and refuse overlapping writers. Covered by `TestPipelineWritersRespectBusySession`, `TestOverlappingTranscriptionsRefuseSecondWriter`."
impact: fix
related_intents: [itd-2612281445280803]
---

A concurrent evidence update can run while capture or another replacement owns the session.
