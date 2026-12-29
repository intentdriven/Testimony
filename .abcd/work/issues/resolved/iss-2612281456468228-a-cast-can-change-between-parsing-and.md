---
schema_version: 1
id: "iss-2612281456468228"
slug: "a-cast-can-change-between-parsing-and"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cast/cast_test.go"
remedy: "Archive the scanned bytes and restore earlier interactions if archive publication fails."
resolution: "Archive the scanned bytes and restore earlier interactions if archive publication fails. Covered by `TestArchiveUsesTheBytesScanned`, `TestImportRestoresInteractionsIfArchivePublicationFails`, `TestReadOnlyArchiveKeepsPriorImport`."
impact: fix
related_intents: [itd-2612281445280803]
---

A cast can change between parsing and archiving, or leave new interactions behind on a later error.
