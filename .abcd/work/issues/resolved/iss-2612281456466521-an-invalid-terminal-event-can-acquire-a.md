---
schema_version: 1
id: "iss-2612281456466521"
slug: "an-invalid-terminal-event-can-acquire-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cast/cast_test.go"
remedy: "Check the tuple, timestamp and payload on both supported cast formats before touching a prior import."
resolution: "Check the tuple, timestamp and payload on both supported cast formats before touching a prior import. Covered by `TestInvalidCastKeepsPriorImport`, `TestScanCastRefusals`, `TestInvalidTimestampWithExplicitOffsetNamesHeaderRepair`."
impact: fix
related_intents: [itd-2612281445280803]
---

An invalid terminal event can acquire a false time or an incomplete payload.
