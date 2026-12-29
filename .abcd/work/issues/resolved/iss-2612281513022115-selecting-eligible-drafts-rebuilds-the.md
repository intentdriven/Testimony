---
schema_version: 1
id: "iss-2612281513022115"
slug: "selecting-eligible-drafts-rebuilds-the"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "First-run performance review, 27 December 2026, additional measurements"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/drafttests/performance_test.go"
remedy: "Reuse effective statuses while selecting confirmed candidates."
resolution: "BenchmarkDraftEligibility covers 750 candidates. The first-run review measures 441,112 bytes falling to 172,320."
impact: fix
related_intents: [itd-2612281445307644]
---

Selecting eligible drafts rebuilds the effective status map.
