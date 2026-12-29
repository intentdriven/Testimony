---
schema_version: 1
id: "iss-2612281457516026"
slug: "a-release-verification-failure-leaves"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Installation and local interface review, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Retain verification and show an alternative source build in the same destination."
resolution: "The offline checksum and download failure cases check for the source command and the requested directory. The historical hosted verification response remains unconfirmed."
impact: fix
related_intents: [itd-2612281445248811]
---

A release verification failure leaves the operator without a source route.
