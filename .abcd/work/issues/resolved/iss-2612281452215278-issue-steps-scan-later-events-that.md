---
schema_version: 1
id: "iss-2612281452215278"
slug: "issue-steps-scan-later-events-that"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 26"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/coderefs/performance_test.go"
remedy: "Stop at the first later timestamp."
resolution: "The recorded comparison measures 501 entries inspected → 2. Evidence from `BenchmarkIssueSteps`."
impact: fix
related_intents: [itd-2612281445307644]
---

Issue steps scan later events that cannot precede the finding.
