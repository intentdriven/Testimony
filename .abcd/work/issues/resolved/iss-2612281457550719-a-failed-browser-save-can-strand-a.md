---
schema_version: 1
id: "iss-2612281457550719"
slug: "a-failed-browser-save-can-strand-a"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Installation and local interface review, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/testdata/browser/checks.js"
remedy: "Keep the samples available for retry and recovery download."
resolution: "The browser fixture compares a downloaded recovery WAV byte for byte with the later successful save."
impact: fix
related_intents: [itd-2612281446377500]
---

A failed browser save can strand a recorded session in the tab.
