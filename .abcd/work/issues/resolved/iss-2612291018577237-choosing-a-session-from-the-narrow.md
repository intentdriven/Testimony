---
schema_version: 1
id: "iss-2612291018577237"
slug: "choosing-a-session-from-the-narrow"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Responsive browser and keyboard checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Return focus to the toggle if it owns focus during the change of session."
resolution: "The narrow browser opens a session from filtered results and finds focus on the new header control. The existing desktop selection still retains focus on its original button."
impact: fix
resolved_by:
  intent: "itd-2612290948225168"
  spec: "spc-2612290949110170"
---

Choosing a session from the narrow drawer loses keyboard focus when the workspace moves its library toggle into the new header.
