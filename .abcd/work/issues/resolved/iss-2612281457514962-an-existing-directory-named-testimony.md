---
schema_version: 1
id: "iss-2612281457514962"
slug: "an-existing-directory-named-testimony"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Installation and local interface review, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Reject occupied directory destinations in advance."
resolution: "The directory collision fixture verifies an early refusal with the existing contents intact."
impact: fix
related_intents: [itd-2612281445248811]
---

An existing directory named testimony can receive a hidden staged file while the installer reports success.
