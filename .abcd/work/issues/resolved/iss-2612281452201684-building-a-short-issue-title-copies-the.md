---
schema_version: 1
id: "iss-2612281452201684"
slug: "building-a-short-issue-title-copies-the"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 25"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/coderefs/performance_test.go"
remedy: "Keep only the first 80 runes and check for overflow."
resolution: "The recorded comparison measures 92,448 → 288 B for a 17 KB quote. Evidence from `BenchmarkIssueTitle`."
impact: fix
related_intents: [itd-2612281445307644]
---

Building a short issue title copies the full quote twice.
