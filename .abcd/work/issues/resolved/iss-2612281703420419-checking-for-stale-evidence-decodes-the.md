---
schema_version: 1
id: "iss-2612281703420419"
slug: "checking-for-stale-evidence-decodes-the"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/status.go"
remedy: "Compare the stored values on the existing validation pass and continue validating after the first difference."
resolution: "TestComparisonReusesDecodedTimeline passes in the three test configurations. Five paired 30,000-record trials reduce median bytes from 26,206,578 to 14,864,696."
impact: fix
resolved_by:
  intent: "itd-2612281445307644"
  spec: "spc-2612281448064313"
---

Checking for stale evidence decodes the same timeline twice. An unchanged re-import of 4,096 clicks costs 114,794 allocations against 73,961 for two independent full reads.
