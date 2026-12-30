---
schema_version: 1
id: "iss-2612300159357988"
slug: "cancelling-a-request-for-analysis-can"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/analysis.go"
remedy: "Respect cancellation while reading timeline data and building the request. Stop without a partial document or a spurious error response."
resolution: "Check cancellation while loading and writing the analysis prompt. An abandoned 24,000-row request uses 30 ms median process CPU against 250 ms, and complete requests still include every row."
impact: fix
---

Cancelling a request for analysis can still build the entire response. A closed request and a completed download each consume 270 ms of CPU on a synthetic 24,000-row session.
