---
schema_version: 1
id: "iss-2612292339065342"
slug: "the-installer-downgrades-failed"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Check support separately. Once verification begins treat any nonzero status as a failed installation."
resolution: "Determine verifier compatibility separately. Tests reject verification failures with misleading diagnostics and an inconclusive capability probe. A recognised older CLI still gets the checksum-only notice."
impact: fix
---

The installer downgrades failed provenance verification to a checksum-only install when diagnostic text happens to mention an unknown flag.
