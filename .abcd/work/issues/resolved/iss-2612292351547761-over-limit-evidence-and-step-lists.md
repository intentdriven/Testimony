---
schema_version: 1
id: "iss-2612292351547761"
slug: "over-limit-evidence-and-step-lists"
severity: "major"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/analyze/validate.go"
remedy: "Reject excessive counts once, preserve errors on independent fields, and avoid materializing oversized string arrays."
resolution: "A bounded decoder counts excessive items without retaining the strings. Findings and draft checks report the size and independent errors without a diagnostic per item. Coverage includes embedded commas, invalid types, and 50,001 entries."
impact: fix
---

Over-limit evidence and step lists generate one error per item, repeating expensive checks for lists already known to be invalid.
