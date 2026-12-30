---
id: dcn-2612290907274930
slug: playback-waits-for-recording-metadata
date: 2026-12-29
door: two-way
risk: low
reverse: "Restore the display clock throughout playback and document that drawing delays can also delay the visible playhead."
files: ["internal/webui/assets/timeline.js", "internal/webui/testdata/browser/checks.js"]
---
2026-12-29 — Playback waits for recording metadata and follows media progress during recorded sound. Silent intervals use the display clock. A later seek takes priority over a replay request, and a delayed frame at the start cannot skip the first sample.
