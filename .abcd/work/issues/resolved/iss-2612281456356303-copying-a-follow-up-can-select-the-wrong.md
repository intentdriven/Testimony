---
schema_version: 1
id: "iss-2612281456356303"
slug: "copying-a-follow-up-can-select-the-wrong"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/getting_started_test.go"
remedy: "Preserve the invoked command and quote each path as a single argument."
resolution: "Preserve the invoked command and quote each path as a single argument. Covered by `TestSampleUsesInvokedCommand`, `TestSampleCommandsHandleLeadingDash`, `TestFollowUpUsesExactExecutableWithUnprintablePath`."
impact: fix
related_intents: [itd-2612281445272390]
---

Copying a follow-up can select the wrong executable or treat a path as shell input.
