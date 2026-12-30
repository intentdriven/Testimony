---
schema_version: 1
id: "iss-2612281456372475"
slug: "a-failed-document-write-can-leave-a"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/cli_test.go"
remedy: "Propagate stdout failures in analysis, test drafting and mapping, including the real closed-pipe case."
resolution: "Propagate stdout failures in analysis, test drafting and mapping, including the real closed-pipe case. Covered by `TestDocumentCommandsReportFailedStdout`, `TestClosedStdout`."
impact: fix
related_intents: [itd-2612281445272390]
---

A failed document write can leave a caller with neither text nor an error.
