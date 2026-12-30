---
schema_version: 1
id: "iss-2612300009161324"
slug: "a-session-details-window-can-remain"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Dismiss the previous details on navigation without interrupting active capture or setup flows."
resolution: "The session transition dismisses the previous details dialog. The Firefox test checks Back with a detail panel open and confirms the previous contents are inert or gone."
impact: fix
---

A session details window can remain visible over a different session after using browser history.
