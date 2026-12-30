---
schema_version: 1
id: "iss-2612281456475118"
slug: "crlf-and-a-final-unterminated-row-can-be"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/session/limits_test.go"
remedy: "Use the bytes actually consumed to check both row and total sizes."
resolution: "Use the bytes actually consumed to check both row and total sizes. Covered by `TestReadersCountRawJSONLBytes`, `TestScanCastCountsRawFileBytes`, `TestScanCastAcceptsUnterminatedLineAtLimit`, `TestAppendRecordChecksActualFraming`."
impact: fix
related_intents: [itd-2612281445280803]
---

CRLF and a final unterminated row can be counted incorrectly at file limits.
