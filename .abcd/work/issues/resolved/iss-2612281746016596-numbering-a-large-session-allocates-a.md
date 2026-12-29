---
schema_version: 1
id: "iss-2612281746016596"
slug: "numbering-a-large-session-allocates-a"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/timeline.go"
remedy: "Append the three-digit or wider positive ordinal to a local buffer shared by the two ID formats. Preserve the prefix and number assigned to each source row."
resolution: "Allocation checks cover all four digit widths. In five paired runs, the 30,000-event merge from the same sorted index needs 60,004 allocations against 89,753 and transcription of 1,000 aligned segments needs 2,001 against 2,747."
impact: fix
resolved_by:
  intent: "itd-2612281445307644"
  spec: "spc-2612281448064313"
---

Numbering a large session allocates a separate formatting argument for each larger event and utterance number. The two paths allocate 1,793 and 1,794 objects for 1,024 IDs.
