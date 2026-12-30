---
schema_version: 1
id: "iss-2612290941496504"
slug: "during-decoding-or-saving-the-form"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Browser evidence review and responsive interface checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/capture.js"
remedy: "Freeze the editable fields during the operation and enable them again if it fails. Keep the recovery download available."
resolution: "The Firefox acceptance test checks the three recording fields and all eight import fields, then checks that a failed save restores editing and a retry preserves every audio byte."
impact: fix
resolved_by:
  intent: "itd-2612281446377500"
  spec: "spc-2612281448078386"
---

During decoding or saving the form accepts changes to participant, files and timing which disappear when the earlier values save.
