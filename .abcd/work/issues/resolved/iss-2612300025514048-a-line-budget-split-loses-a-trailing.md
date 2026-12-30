---
schema_version: 1
id: "iss-2612300025514048"
slug: "a-line-budget-split-loses-a-trailing"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cast/coalesce.go"
remedy: "Keep all fragments when the size cap splits a terminal line. Drop ordinary unsplit blank lines as before."
resolution: "Tests cover leading spaces, a blank middle fragment, trailing spaces, a reset sequence and a newline at a size split. The production CLI preserves the complete 4 MiB boundary fixture through merge."
impact: fix
---

A line-budget split loses a trailing newline, leading spaces or a middle chunk containing only spaces when each piece is tested separately for blankness.
