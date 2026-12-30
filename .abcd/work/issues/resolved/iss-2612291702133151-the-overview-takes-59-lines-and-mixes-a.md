---
schema_version: 1
id: "iss-2612291702133151"
slug: "the-overview-takes-59-lines-and-mixes-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "CLI help and installer review, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/cli.go"
remedy: "Use the user's verb-first names and a single compact list. Retain aliases and show detailed flags per topic."
resolution: "The 24-line overview leads to verb-specific help. Both spellings reach the same renderer, and direct decisions update the selected queue."
impact: fix
resolved_by:
  intent: "itd-2612281445272390"
  spec: "spc-2612281448034235"
---

The overview takes 59 lines and mixes a finished sample with the clicks-only demo. Drafting, mapping and review use unrelated spellings.
