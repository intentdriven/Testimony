---
schema_version: 1
id: "iss-2612300038107653"
slug: "browser-session-metadata-accepts"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/import.go"
remedy: "Validate a single details object and reject duplicate fields before publishing any session files."
resolution: "The handler rejects repeated fields, null, extra objects and oversize metadata. The production API test confirms zero new sessions after invalid uploads and accepts a valid session."
impact: fix
---

Browser session metadata accepts repeated participant or clock fields and a null object. This can save the wrong participant or misalign a recording.
