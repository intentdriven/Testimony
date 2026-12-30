---
schema_version: 1
id: "iss-2612300237397644"
slug: "the-built-in-controls-on-an-unindexed"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/replay.js"
remedy: "Follow the actual video playback rate on the narration track and verify a change with native controls."
resolution: "Listen for playback rate changes and apply them to the voice track. The local sample in Chromium keeps both tracks at 1.5 times speed with the native controls and retains the duration warning."
impact: fix
---

The built-in controls on an unindexed screen recording change video speed without changing the separate microphone track. Narration plays at the wrong speed and the player repeatedly corrects its position.
