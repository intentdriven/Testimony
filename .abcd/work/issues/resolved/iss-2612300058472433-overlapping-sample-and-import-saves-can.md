---
schema_version: 1
id: "iss-2612300058472433"
slug: "overlapping-sample-and-import-saves-can"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Order library snapshots by request independently of the selected session. Preserve later search and navigation."
resolution: "Firefox holds the two post-save lists until a reviewer has switched sessions. Both completed sessions remain visible and the reviewer stays on the chosen session."
impact: fix
---

Overlapping sample and import saves can lose the newer session in the library after navigating away. Applying the first response changes the map identity and suppresses the second.
