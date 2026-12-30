---
schema_version: 1
id: "iss-2612281457540090"
slug: "a-local-cgo-source-build-using-go-1-22"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "Installation and local interface review, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "README.md"
remedy: "Document a tested source configuration without changing the release compiler."
resolution: "The first-run review records the launch failure and a working cgo-free build. Source guidance offers a compatible route."
impact: fix
related_intents: [itd-2612281445248811]
---

A local cgo source build using Go 1.22 on a recent Mac can fail at launch.
