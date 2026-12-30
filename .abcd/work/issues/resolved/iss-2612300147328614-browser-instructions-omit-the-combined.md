---
schema_version: 1
id: "iss-2612300147328614"
slug: "browser-instructions-omit-the-combined"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "docs/reference/session-directory.md"
remedy: "Place the limits beside the affected fields and import steps."
resolution: "Document per-record and combined JSONL limits at import, browser input and metadata limits, and the offset sidecar limit. The documentation checks pass."
impact: fix
---

Browser instructions omit the combined timeline and encoded line limits. File reference limits omit the metadata and audio offset limits.
