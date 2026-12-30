---
schema_version: 1
id: "iss-2612281452251026"
slug: "appending-after-an-unterminated-line"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 37"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/session/performance_test.go"
remedy: "Search backwards in blocks only to the delimiter or line limit."
resolution: "The recorded comparison measures 4,194,305 → 4,097 bytes read for a delimiter 19 bytes from the end. Evidence from `TestCheckFramingStopsAtNearbyNewline`, `TestCheckFramingLastAllowedDelimiter`."
impact: fix
related_intents: [itd-2612281445307644]
---

Appending after an unterminated line reads a whole 4 MiB tail.
