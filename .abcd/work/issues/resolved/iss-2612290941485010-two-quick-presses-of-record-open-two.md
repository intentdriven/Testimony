---
schema_version: 1
id: "iss-2612290941485010"
slug: "two-quick-presses-of-record-open-two"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Browser evidence review and responsive interface checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Check for an open dialog after loading the capture module and keep the first one in charge."
resolution: "Two activations in the same turn produce one recording dialog on both compact and desktop Firefox. The optional recording test still captures and saves the synthetic microphone."
impact: fix
resolved_by:
  intent: "itd-2612281446377500"
  spec: "spc-2612281448078386"
---

Two quick presses of Record open two capture sheets while the browser is still loading the capture code. Closing the top sheet reveals a second blank recording.
