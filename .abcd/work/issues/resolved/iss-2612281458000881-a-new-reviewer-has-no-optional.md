---
schema_version: 1
id: "iss-2612281458000881"
slug: "a-new-reviewer-has-no-optional"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Independent intent comparison, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/review/review.go"
remedy: "Add an opt-in guided question and require an explicit confirmation."
related_intents: [itd-2612281446385526]
resolution: "Guided review explains numbered choices, previews edits and targets, and asks for an explicit yes. The three public review walks preserve pending items after Back, Skip, Quit, EOF and an unwritable prompt."
impact: additive
resolved_by:
  intent: "itd-2612281446385526"
  spec: "spc-2612281448085519"
---

A new reviewer has no optional explanation or preview before a decision is saved.
