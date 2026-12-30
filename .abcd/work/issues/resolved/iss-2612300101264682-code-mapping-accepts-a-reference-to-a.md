---
schema_version: 1
id: "iss-2612300101264682"
slug: "code-mapping-accepts-a-reference-to-a"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/coderefs/ingest.go"
remedy: "Check that findings still match the validated input at the point of publishing code references."
resolution: "The final source check detects a change to the confirmed finding even while the mapping command reads stdin. The two-process CLI check preserves the previous references."
impact: fix
---

Code mapping accepts a reference to a rejected finding when a reviewer corrects the verdict while the answer is being read.
