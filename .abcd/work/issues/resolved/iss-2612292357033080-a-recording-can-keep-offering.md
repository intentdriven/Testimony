---
schema_version: 1
id: "iss-2612292357033080"
slug: "a-recording-can-keep-offering"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Refresh readiness on a service-unavailable response, preserve newer setup choices, and leave the recording selected."
resolution: "Firefox simulates an unavailable engine, a delayed library response, a manual Tiny English choice, and a busy transcription. The recording retains the correct setup action and model while busy responses leave readiness unchanged."
impact: fix
---

A recording can keep offering transcription when the engine or model disappears. Another library request can undo a successful setup check with stale speech information.
