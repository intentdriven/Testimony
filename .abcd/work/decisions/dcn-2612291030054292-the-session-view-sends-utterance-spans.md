---
id: dcn-2612291030054292
slug: the-session-view-sends-utterance-spans
date: 2026-12-29
door: two-way
risk: low
reverse: "Restore the word array in the detail response if playback gains word-level selection. Compare the response size and memory use on a long transcript."
files: ["internal/webui/library.go", "internal/webui/library_test.go"]
---
2026-12-29 — The session view sends utterance spans to the player and keeps the complete word alignment in the stored timeline and the analysis download. Projecting only the response preserves the shared reader, validation and evidence format.
