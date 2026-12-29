---
schema_version: 1
id: "iss-2612281452239415"
slug: "review-retains-all-drafts-and-decisions"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 32"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/drafttests/performance_test.go"
remedy: "Validate the full stream but retain only selected records."
resolution: "The recorded comparison measures 1,601,022 → 1,080,575 B for 750 drafts. Evidence from `BenchmarkVerifyDraft`, `TestParseTargetsRetainsOnlyRequestedFindings`."
impact: fix
related_intents: [itd-2612281445307644]
---

Review retains all drafts and decisions to verify one target under lock.
