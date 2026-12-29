---
schema_version: 1
id: "iss-2612281456384578"
slug: "a-saved-file-can-be-hard-to-recover"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/getting_started_test.go"
remedy: "Report the location of saved work and keep the unsuccessful delivery status."
resolution: "Report the location of saved work and keep the unsuccessful delivery status. Covered by `TestFailedConfirmationReportsSavedWork`."
impact: fix
related_intents: [itd-2612281445272390]
---

A saved file can be hard to recover after the confirmation stream closes.
