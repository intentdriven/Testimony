---
schema_version: 1
id: "iss-2612281513040353"
slug: "a-publisher-can-finish-without-checking"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Independent comparison of local changes, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/release.yml"
remedy: "Compare the downloaded checksums and run the installer against the published assets."
resolution: "The release workflow checks downloaded assets against the build manifest, runs the offline fixture and checks the public installer for public releases. Hosted execution remains unverified."
impact: fix
related_intents: [itd-2612281445248811]
---

A publisher can finish without checking the distributed archives through the installation path.
