---
schema_version: 1
id: "iss-2612281513015494"
slug: "short-jsonl-rows-pay-unnecessary-decoder"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "First-run performance review, 27 December 2026, additional measurements"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/session/performance_test.go"
remedy: "Choose the plain row decoder by Go build configuration and preserve line limits and parse errors."
resolution: "TestReadPlainJSONLBoundsShortRowAllocations and TestReadPlainJSONLMatchesReadJSONL cover the fast path. The first-run review separates the two JSON implementations."
impact: fix
related_intents: [itd-2612281445307644]
---

Short JSONL rows pay unnecessary decoder costs across Go JSON implementations.
