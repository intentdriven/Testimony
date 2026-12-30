---
schema_version: 1
id: "iss-2612300136472110"
slug: "the-installer-prints-a-malformed-version"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Accept one safe release name before building either the asset URL or the temporary filename. Leave valid overrides usable."
resolution: "Reject unsafe path and URL components before printing or downloading a release. The offline tests see no fetch for malformed flags."
impact: fix
---

The installer prints a malformed version argument and attempts a download even when the tag contains a line break, a path separator, or a URL delimiter.
