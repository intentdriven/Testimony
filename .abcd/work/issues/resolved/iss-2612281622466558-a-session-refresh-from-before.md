---
schema_version: 1
id: "iss-2612281622466558"
slug: "a-session-refresh-from-before"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Only apply responses to the active session revision after successful speech recognition."
resolution: "The browser check releases an old session response after successful recognition and retains the new utterance."
impact: fix
resolved_by:
  intent: "itd-2612281446379226"
  spec: "spc-2612281448072828"
---

A session refresh from before transcription can hide the new utterance and offer transcription again when it arrives after the successful run.
