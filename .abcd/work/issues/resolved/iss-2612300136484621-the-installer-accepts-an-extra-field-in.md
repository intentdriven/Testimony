---
schema_version: 1
id: "iss-2612300136484621"
slug: "the-installer-accepts-an-extra-field-in"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Read one two-field row for the asset and check the digest format before comparison. Keep malformed content out of diagnostics."
resolution: "Require exactly two fields and 64 hexadecimal digits for the selected archive. Reject duplicate entries without echoing malformed data. The local native archive and synthetic shell suites pass."
impact: fix
---

The installer accepts an extra field in the checksum row for the selected asset. Malformed digests can also be echoed verbatim, and duplicate entries look like mismatched downloads.
