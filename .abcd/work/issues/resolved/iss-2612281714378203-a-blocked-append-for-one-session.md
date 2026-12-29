---
schema_version: 1
id: "iss-2612281714378203"
slug: "a-blocked-append-for-one-session"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/server.go"
remedy: "Use the append lock on the findings file and validate its revision independently for each request."
resolution: "TestBrowserReviewRechecksRevisionUnderAppendLock first times out for the independent session. It now confirms that decision while the other file stays locked, rejects the stale request and permits a refreshed correction."
impact: fix
resolved_by:
  intent: "itd-2612281446367122"
  spec: "spc-2612281448061205"
---

A blocked append for one session prevents the browser from saving a different session because a mutex covers the whole library.
