---
schema_version: 1
id: "iss-2612281456509772"
slug: "json-size-measurement-can-disagree-with"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/session/session_test.go"
remedy: "Measure and write the same representation including pointer-only encoders."
resolution: "Measure and write the same representation including pointer-only encoders. Covered by `TestEncodedLenMatchesWriteJSONL`."
impact: fix
related_intents: [itd-2612281445280803]
---

JSON size measurement can disagree with the written result for addressable record fields.
