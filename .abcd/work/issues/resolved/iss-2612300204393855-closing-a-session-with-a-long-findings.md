---
schema_version: 1
id: "iss-2612300204393855"
slug: "closing-a-session-with-a-long-findings"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/analyze/analyze.go"
remedy: "Cancel between findings records and skip revision computation and report text on closed reads. Keep all committed decisions intact."
resolution: "Check cancellation between review records and while projecting and rendering findings. Interrupted reads of a synthetic 10 MB review use 20 ms median process CPU and return no partial data."
impact: fix
---

Closing a session with a long findings file still parses the remaining review records and computes a response. The same work happens when closing a report.
