---
schema_version: 1
id: "iss-2612281601012442"
slug: "the-draft-back-regression-checks-only"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Independent review of the guided Back regression, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/drafttests/review_test.go"
remedy: "Read the complete decision history after accepting the original and require exactly one unedited decision."
resolution: "TestGuidedDraftBackRestoresOriginal verifies the entire decision list. A temporary test overlay adding an extra edit passes the older assertion and fails the strengthened one. The actual code passes."
impact: internal
resolved_by:
  intent: "itd-2612281446385526"
  spec: "spc-2612281448085519"
---

The draft Back regression checks only the final effective verdict. An unintended edit followed by acceptance can pass that assertion.
