---
schema_version: 1
id: "iss-2612281452217913"
slug: "rendering-drafts-and-reviewing"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 27"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/drafttests/performance_test.go"
remedy: "Index displayed IDs once."
resolution: "The recorded comparison measures 281,625 comparisons → 750 inserts and 750 lookups. Evidence from `BenchmarkRenderManyDrafts`."
impact: fix
related_intents: [itd-2612281445307644]
---

Rendering drafts and reviewing references repeatedly search all findings.
