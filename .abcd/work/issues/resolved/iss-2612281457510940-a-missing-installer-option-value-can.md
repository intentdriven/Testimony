---
schema_version: 1
id: "iss-2612281457510940"
slug: "a-missing-installer-option-value-can"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Installation and local interface review, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Require an explicit value before processing the next option."
resolution: "The offline installer fixture checks missing and empty option arguments before any request."
impact: fix
related_intents: [itd-2612281445248811]
---

A missing installer option value can consume the following option and start a download.
