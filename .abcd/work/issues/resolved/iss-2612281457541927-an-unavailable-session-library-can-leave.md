---
schema_version: 1
id: "iss-2612281457541927"
slug: "an-unavailable-session-library-can-leave"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Installation and local interface review, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/testdata/browser/checks.js"
remedy: "Provide a retry action and preserve access to setup guidance."
resolution: "The narrow Firefox trial restores the directory, retries and opens a sample."
impact: fix
related_intents: [itd-2612281446367122]
---

An unavailable session library can leave a narrow browser with no recovery route.
