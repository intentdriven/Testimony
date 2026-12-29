---
schema_version: 1
id: "iss-2612281452218201"
slug: "overlapping-evidence-windows-repeatedly"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 28"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/drafttests/performance_test.go"
remedy: "Reuse its span in the request by entry identity."
resolution: "The recorded comparison measures 65,459 → 5,995 allocations for 60 windows. Evidence from `BenchmarkEmitOverlappingWindows`."
impact: fix
related_intents: [itd-2612281445307644]
---

Overlapping evidence windows repeatedly serialise the same event.
