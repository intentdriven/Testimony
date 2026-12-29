---
schema_version: 1
id: "iss-2612281452182420"
slug: "report-partitioning-copies-both-streams"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 20"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/report/performance_test.go"
remedy: "Index events by pointer and match each speech entry as it renders."
resolution: "The recorded comparison measures 11,002,770 → 9,577,810 B per 8,192 entries. Evidence from `BenchmarkReportPartition`."
impact: fix
related_intents: [itd-2612281445307644]
---

Report partitioning copies both streams and stores all joins.
