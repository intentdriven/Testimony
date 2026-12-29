---
schema_version: 1
id: "iss-2612290946393181"
slug: "a-library-refresh-can-list-a-new-offline"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Browser evidence review and responsive interface checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/sample/sample.go"
remedy: "Build in a private hidden directory under the selected library. Publish by renaming it only after the report is complete."
resolution: "A controlled transcript read confirms the library sees no manifest during the build or on interruption. Go checks cover successful creation, complete report and timeline, distinct sessions, prior reviews and the browser sample."
impact: fix
resolved_by:
  intent: "itd-2612281443293716"
  spec: "spc-2612281447591798"
---

A library refresh can list a new offline sample as soon as its manifest appears, before the transcript, timeline or report is available. A failed build can then disappear from under the reviewer.
