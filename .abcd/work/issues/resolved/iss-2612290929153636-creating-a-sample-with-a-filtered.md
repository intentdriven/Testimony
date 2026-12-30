---
schema_version: 1
id: "iss-2612290929153636"
slug: "creating-a-sample-with-a-filtered"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local browser library and navigation checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Update the visible list at the same time as the query. Do not rely on completion of the next request to reset the filter."
resolution: "The existing-session fixture holds the library response after sample creation and opens another row. All original rows are visible when the superseded response arrives, with an empty query."
impact: fix
resolved_by:
  intent: "itd-2612281446367122"
  spec: "spc-2612281448061205"
---

Creating a sample with a filtered library clears the query immediately. A later selection that supersedes the list request can leave hidden results under an empty search box.
