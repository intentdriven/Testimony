---
schema_version: 1
id: "iss-2612281457526853"
slug: "the-first-run-hint-can-recommend"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Installation and local interface review, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/tests/installer.sh"
remedy: "Check help for the actual staged executable before suggesting features."
resolution: "The offline installer distinguishes the sample, browser and older command sets."
impact: fix
related_intents: [itd-2612281445248811]
---

The first-run hint can recommend unavailable commands from a different release.
