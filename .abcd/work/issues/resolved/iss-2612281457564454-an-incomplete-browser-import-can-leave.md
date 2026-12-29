---
schema_version: 1
id: "iss-2612281457564454"
slug: "an-incomplete-browser-import-can-leave"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Installation and local interface review, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/import_test.go"
remedy: "Stage validated files together and publish a separate complete session."
resolution: "TestIncompleteImportLeavesLibraryAlone checks the listing after a refused import."
impact: fix
related_intents: [itd-2612281446377500]
---

An incomplete browser import can leave partial evidence in the library.
