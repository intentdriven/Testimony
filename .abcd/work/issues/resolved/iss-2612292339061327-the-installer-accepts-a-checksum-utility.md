---
schema_version: 1
id: "iss-2612292339061327"
slug: "the-installer-accepts-a-checksum-utility"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Check the command status before extracting the digest and fail before unpacking the release archive."
resolution: "Capture the digest command status before parsing its single hash. A synthetic utility that prints the expected hash and fails leaves the install directory untouched."
impact: fix
---

The installer accepts a checksum utility that prints a matching digest and exits unsuccessfully because a pipeline hides the first exit status.
