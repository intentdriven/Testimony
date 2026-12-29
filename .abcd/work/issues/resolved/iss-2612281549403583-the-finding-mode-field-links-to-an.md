---
schema_version: 1
id: "iss-2612281549403583"
slug: "the-finding-mode-field-links-to-an"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Markdown link and claim check, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "docs/reference/session-directory.md"
remedy: "Describe both valid values and the filters in ConfirmedFindings directly beside the field."
resolution: "The schema names the default and the exclusion of reference studies from both requests. Both drafting and mapping test suites pass. All 343 local links resolve."
impact: internal
resolved_by:
  intent: "itd-2"
---

The finding mode field links to an absent README roadmap and omits how reference findings affect test drafts and source mapping.
