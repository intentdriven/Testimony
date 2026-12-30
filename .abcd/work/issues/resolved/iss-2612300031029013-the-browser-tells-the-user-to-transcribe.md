---
schema_version: 1
id: "iss-2612300031029013"
slug: "the-browser-tells-the-user-to-transcribe"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/timeline.js"
remedy: "Match the hint for an empty timeline to the actions available on that session."
resolution: "Firefox opens a session with saved audio and a CLI transcript, sees Build timeline, and verifies the resulting event. The full 23-window browser suite passes."
impact: fix
---

The browser tells the user to transcribe a recording even after the CLI has produced a transcript and the next action is Build timeline.
