---
schema_version: 1
id: "iss-2612281457554801"
slug: "library-search-by-participant-has-no"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Installation and local interface review, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/testdata/browser/checks.js"
remedy: "Exercise participant matching, clearing a filter and opening a filtered session."
resolution: "The search fixture detects the loss of participant matching and passes at desktop and phone widths."
impact: fix
related_intents: [itd-2612281446367122]
---

Library search by participant has no direct regression check.
