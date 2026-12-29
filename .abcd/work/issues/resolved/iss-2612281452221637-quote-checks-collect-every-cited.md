---
schema_version: 1
id: "iss-2612281452221637"
slug: "quote-checks-collect-every-cited"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 30"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/analyze/performance_test.go"
remedy: "Match in place while checking all IDs."
resolution: "The recorded comparison measures 5 → 0 allocations for 64 citations. Evidence from `BenchmarkValidateCitedQuote`."
impact: fix
related_intents: [itd-2612281445307644]
---

Quote checks collect every cited utterance in a temporary list.
