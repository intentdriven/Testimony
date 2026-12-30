---
schema_version: 1
id: "iss-2612300216369966"
slug: "a-finding-whose-on-disk-id-contains-an"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/library.go"
remedy: "Return the clean identifier that the form accepts, including duplicate targets. Keep the original on-disk keys for matching and revision validation."
resolution: "Clean finding IDs and duplicate targets after resolving statuses from the stored records. Live confirmation and duplicate selection succeed, original IDs remain intact, and stale submissions still fail."
impact: fix
---

A finding whose on-disk ID contains an invisible formatting character appears to have a valid ID, but Confirm and Duplicate from the browser both fail. CLI review can address the same finding.
