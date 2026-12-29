---
id: dcn-2612291434146775
slug: the-capture-clock-waits-for-the
date: 2026-12-29
door: two-way
risk: low
reverse: "Stop indexing new recordings and retain support for reading both versions."
files: ["internal/webui/assets/capture.js", "internal/webui/assets/webm.js"]
---
2026-12-29 — The capture clock waits for the microphone to advance. New single-track browser WebM recordings receive a seek index for their keyframes. The encoder payload stays intact and existing files are read only.
