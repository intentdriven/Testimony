---
schema_version: 1
id: "iss-2612281457595901"
slug: "a-seek-at-the-end-of-a-recording-can"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Installation and local interface review, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/testdata/browser/checks.js"
remedy: "Wait for metadata, constrain the requested time and stop prior playback on a session change."
resolution: "The browser trial verifies actual seek time, selection and playback on session changes."
impact: fix
related_intents: [itd-2612281446379396]
---

A seek at the end of a recording can fail while the browser loads metadata.
