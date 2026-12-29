---
schema_version: 1
id: "iss-2612281513036317"
slug: "an-immutable-release-tag-can-name-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Independent comparison of local changes, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/auto-release.yml"
remedy: "Check the installer pin against the selected tag before tag creation and before building."
resolution: "Both the automatic tag path and the release build check the pin. This is a workflow inspection. No hosted release runs in this comparison."
impact: fix
related_intents: [itd-2612281445248811]
---

An immutable release tag can name a revision with a different installer version.
