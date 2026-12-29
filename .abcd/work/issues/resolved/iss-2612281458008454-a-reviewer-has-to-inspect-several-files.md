---
schema_version: 1
id: "iss-2612281458008454"
slug: "a-reviewer-has-to-inspect-several-files"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Independent intent comparison, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/cli.go"
remedy: "Expose one read-only summary with a runnable next action."
related_intents: [itd-2612281446385526]
resolution: "The built CLI shows a read-only start view or session summary. TestStatusUsesTheActualReviewQueues and the real terminal trial show pending findings, tests and references directing the next action."
impact: additive
resolved_by:
  intent: "itd-2612281446385526"
  spec: "spc-2612281448085519"
---

A reviewer has to inspect several files or commands to find the next pending decision.
