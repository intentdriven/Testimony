---
schema_version: 1
id: "iss-2612281452166624"
slug: "size-checks-encode-the-rest-of-a-session"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 12"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/performance_test.go"
remedy: "Stop at the first excess."
resolution: "The recorded comparison measures 55,014,536 → 17,458,857 B for 48 one-MiB events. Evidence from `BenchmarkCheckSizeOverBudget`."
impact: fix
related_intents: [itd-2612281445307644]
---

Size checks encode the rest of a session after the total already exceeds the limit.
