---
schema_version: 1
id: "iss-2612300031032344"
slug: "a-selected-empty-evidence-file-or"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/capture.js"
remedy: "Check empty files and validate offset bounds before decoding, keep the form ready for correction and retain server-side validation."
resolution: "The upload regression observes four unnecessary decodes and one upload before the fix and none afterwards, including empty findings and offsets outside the allowed range. The full browser suite passes."
impact: fix
---

A selected empty evidence file or out-of-range audio offset triggers unnecessary recording decoding and upload attempts before refusal.
