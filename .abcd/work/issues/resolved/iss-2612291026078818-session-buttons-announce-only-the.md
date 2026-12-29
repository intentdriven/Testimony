---
schema_version: 1
id: "iss-2612291026078818"
slug: "session-buttons-announce-only-the"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Responsive browser and keyboard checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/findings.js"
remedy: "Name the buttons with the same identifying details that appear on screen."
resolution: "After a library refresh the browser checks the participant and date in the changed summary. The sample checks the time and severity of F-001 and the duplicate target of F-005."
impact: fix
resolved_by:
  intent: "itd-2612290948225168"
  spec: "spc-2612290949110170"
---

Session buttons announce only the application. A reviewer listening to finding names cannot hear the type, timestamp, severity or the original finding for a duplicate.
