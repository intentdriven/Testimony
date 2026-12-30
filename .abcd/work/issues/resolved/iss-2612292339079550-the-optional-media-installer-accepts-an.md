---
schema_version: 1
id: "iss-2612292339079550"
slug: "the-optional-media-installer-accepts-an"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Require successful key retrieval and verification, then match the pinned primary or signer fingerprint in a valid status record and reject invalid signatures before unpacking."
resolution: "Require successful verification and exact status fields. The offline installer fixture exercises primary and subkey signatures, invalid status names, partial identifiers, command failures, expiry, cleanup, and no unpacking after refusal."
impact: fix
---

The optional media installer accepts an unsuccessful or expired GPG status and loose matches on the publisher fingerprint.
