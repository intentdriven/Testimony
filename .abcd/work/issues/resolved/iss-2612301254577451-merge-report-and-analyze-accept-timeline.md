---
schema_version: 1
id: "iss-2612301254577451"
slug: "merge-report-and-analyze-accept-timeline"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Release preparation for v0.5.0: changes listed in the changelog without a record"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/timeline.go"
remedy: "Refuse the data and name the entry that is wrong."
resolution: "merge refuses repeated utterance ids. analyze refuses repeated entry ids. report and analyze refuse an unknown src and an out-of-range time. transcribe refuses a segment whose shifted time is out of range. Each message names the entry."
impact: fix
---

merge, report and analyze accept timeline data they cannot use correctly: repeated entry ids, an unknown src and times beyond the supported range.
