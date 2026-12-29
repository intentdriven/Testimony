---
schema_version: 1
id: "iss-2612281457539822"
slug: "a-second-install-can-attempt-to-install"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Installation and local interface review, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/tests/installer.sh"
remedy: "Look for existing optional tools and include separate tool directories in the shell advice."
resolution: "The custom tool directory fixture performs two installations and checks the returned command both times."
impact: fix
related_intents: [itd-2612281445248811]
---

A second install can attempt to install already available speech tools again.
