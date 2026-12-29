---
schema_version: 1
id: "iss-2612281457521866"
slug: "release-links-and-module-imports-point"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Installation and local interface review, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "go.mod"
remedy: "Use the canonical module and distribution path throughout the tree."
resolution: "The module, Go imports, installer and source instructions agree on the current public repository path."
impact: fix
related_intents: [itd-2612281445248811]
---

Release links and module imports point at the former organisation.
