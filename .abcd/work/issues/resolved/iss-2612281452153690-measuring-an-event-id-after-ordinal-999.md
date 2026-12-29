---
schema_version: 1
id: "iss-2612281452153690"
slug: "measuring-an-event-id-after-ordinal-999"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 11"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/performance_test.go"
remedy: "Count the extra decimal places arithmetically."
resolution: "The recorded comparison measures 1 → 0 allocations per ID. Evidence from `TestEventIDGrowthAtDigitBoundaries`."
impact: fix
related_intents: [itd-2612281445307644]
---

Measuring an event ID after ordinal 999 formats its digits.
