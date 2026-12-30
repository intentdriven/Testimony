---
schema_version: 1
id: "iss-2612281457524476"
slug: "a-release-cut-can-omit-the-archives-and"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Installation and local interface review, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/release.yml"
remedy: "Build, check and attach all four platform archives and the checksum manifest."
resolution: "The workflow includes all four targets and a native staged installation. The local rehearsal covers the archives. Publishing and signing require a separate release."
impact: fix
related_intents: [itd-2612281445248811]
---

A release cut can omit the archives and checksums needed by the installer.
