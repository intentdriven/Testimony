---
schema_version: 1
id: "iss-2612300058474451"
slug: "a-missing-engine-during-transcription"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Refresh speech controls after the 503 preflight refusal and leave the selected session and any open export intact."
resolution: "Firefox holds the engine preflight error until Export opens and confirms the same seek control and download choice survive. The readiness check still updates speech setup."
impact: fix
---

A missing engine during transcription resets the review and closes Export even when the browser already knows the server made no change.
