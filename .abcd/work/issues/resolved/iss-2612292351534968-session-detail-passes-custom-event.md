---
schema_version: 1
id: "iss-2612292351534968"
slug: "session-detail-passes-custom-event"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/library.go"
remedy: "Expose only the typed fields consumed by the player and derive replay bounds from the actual timeline. Leave raw evidence untouched."
resolution: "The player response includes only supported typed fields. A test checks the response against a mixed timeline and verifies the saved bytes remain identical."
impact: fix
---

Session detail passes custom event metadata, unused speech fields and forged replay windows to the browser, including unrelated nested data.
