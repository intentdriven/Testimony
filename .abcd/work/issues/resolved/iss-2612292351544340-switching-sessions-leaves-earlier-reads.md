---
schema_version: 1
id: "iss-2612292351544340"
slug: "switching-sessions-leaves-earlier-reads"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/library.go"
remedy: "Abort superseded detail fetches and stop work on the server when a read is canceled, preserving writes and their refreshes."
resolution: "New session requests cancel superseded detail reads. The server checks cancellation before reading and serializing the library and detail. Firefox verifies the signal and server tests record no response to a canceled request."
impact: fix
---

Switching sessions leaves earlier reads alive. Tests also show a disconnected client still consumes a complete library or detail response.
