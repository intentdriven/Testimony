---
schema_version: 1
id: "iss-2612281452296347"
slug: "an-unterminated-final-line-of-exactly-4"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability review, 27 December 2026, item 8"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/cli_test.go"
remedy: "Use identical line framing rules for review and replacement and keep scanning for earlier decisions."
resolution: "The decision guard accepts this line and checks for human records even beyond the normal total read limit, so an oversized machine answer remains recoverable. Checked by `TestReingestAtUnterminatedLineLimit`, `TestGuardChecksDecisionsPastNormalReadLimit`."
impact: fix
related_intents: [itd-2612281445295177]
---

An unterminated final line of exactly 4 MiB loads but blocks replacement in all three ingest commands.
