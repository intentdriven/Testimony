---
schema_version: 1
id: "iss-2612300132169839"
slug: "a-blocked-destination-hint-in-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/status.go"
remedy: "Keep both the action and its destination within the 40-column summary width."
resolution: "Split the permission hint into two lines. The longest line measures 35 columns for transcription, 33 for a merge and 28 for a report."
impact: fix
---

A blocked-destination hint in the terminal summary reaches 55 columns, wrapping on narrow displays.
