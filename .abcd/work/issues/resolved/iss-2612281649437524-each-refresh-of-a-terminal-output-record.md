---
schema_version: 1
id: "iss-2612281649437524"
slug: "each-refresh-of-a-terminal-output-record"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cast/coalesce.go"
remedy: "Keep one row sizer per import coalescer."
resolution: "TestCastBudgetRefreshReusesEncoder covers the path. Each refresh goes from three allocations to one, with a measured saving of about 4.8 MB on 25,000 output lines."
impact: fix
resolved_by:
  intent: "itd-2612281445307644"
  spec: "spc-2612281448064313"
---

Each refresh of a terminal output record budget constructs a new encoder, twice per line in a long build log.
