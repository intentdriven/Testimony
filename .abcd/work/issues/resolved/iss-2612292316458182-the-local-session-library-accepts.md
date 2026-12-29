---
schema_version: 1
id: "iss-2612292316458182"
slug: "the-local-session-library-accepts"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/server.go"
remedy: "Require a private launch link for the running library. Keep it out of request URLs and provide narrowly scoped links for native media and exports."
resolution: "A per-run private link unlocks the active tab. The platform opener uses a one-time exchange and native media and downloads get read-only grants for the exact choice. HTTP, CLI and browser checks cover unauthorized access, replay, restart, ranges, exports and normal launch."
impact: fix
---

The local session library accepts unauthenticated reads and writes from another client on the same computer while the server is running. The folder permissions alone do not cover the browser interface.
