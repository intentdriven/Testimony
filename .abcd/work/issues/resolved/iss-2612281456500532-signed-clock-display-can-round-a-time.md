---
schema_version: 1
id: "iss-2612281456500532"
slug: "signed-clock-display-can-round-a-time"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/review/review_test.go"
remedy: "Format the absolute magnitude at the shared rounding boundary before applying the sign."
resolution: "Format the absolute magnitude at the shared rounding boundary before applying the sign. Covered by `TestClockRoundsSymmetrically`, `TestReportClockRoundsSymmetrically`."
impact: fix
related_intents: [itd-2612281445293471]
---

Signed clock display can round a time below the half-second boundary upwards.
