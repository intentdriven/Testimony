---
id: dcn-2612291434137426
slug: the-local-speech-guide-checks-the-engine
date: 2026-12-29
door: two-way
risk: low
reverse: "Remove the tab override and keep the launch flags and installed models."
files: ["internal/webui/assets/setup.js", "internal/webui/speech.go"]
---
2026-12-29 — The local speech guide checks the engine and model separately and offers one fixed command at a time. Tiny English needs an explicit selection in the current tab and leaves the launch settings intact.
