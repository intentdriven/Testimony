---
schema_version: 1
id: "iss-2612300233329104"
slug: "the-release-preview-describes-findings"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/shipped/itd-8-local-analysis.md"
remedy: "Mark the findings record format as breaking and warn users to read it with a compatible version."
resolution: "Classify the provenance row as breaking and document the reader requirement. A synthetic ingest with one finding produces two unverified entries in the v0.4.0 report and one in the current reader. The reference and classification checks pass."
impact: internal
---

The release preview describes findings provenance as additive. The v0.4.0 report counts a new provenance line as an extra unverified finding.
