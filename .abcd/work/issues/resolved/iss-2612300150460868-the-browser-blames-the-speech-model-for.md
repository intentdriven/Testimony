---
schema_version: 1
id: "iss-2612300150460868"
slug: "the-browser-blames-the-speech-model-for"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/speech.go"
remedy: "Report the relevant line or file limit, keep speech recognition idle, and preserve the recording without publishing text."
resolution: "Carry size errors from validation and staging to the browser. Verified raw, encoded, and combined limits with the running app. The engine stays idle and original audio remains intact."
impact: fix
---

The browser blames the speech model for oversized timeline inputs. The failure happens before recognition, even when an individual input fits and the merged record exceeds its limit.
