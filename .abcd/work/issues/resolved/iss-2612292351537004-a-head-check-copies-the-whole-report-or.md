---
schema_version: 1
id: "iss-2612292351537004"
slug: "a-head-check-copies-the-whole-report-or"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/server.go"
remedy: "Keep the same validation, metadata and byte count, then skip copying the body on HEAD."
resolution: "GET and HEAD preserve validation, attachment names, and lengths. Tests measure zero response body bytes on HEAD for analysis requests and reports."
impact: fix
---

A HEAD check copies the whole report or analysis body into the HTTP writer even though a preflight consumes only headers.
