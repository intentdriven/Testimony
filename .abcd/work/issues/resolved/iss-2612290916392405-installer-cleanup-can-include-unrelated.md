---
schema_version: 1
id: "iss-2612290916392405"
slug: "installer-cleanup-can-include-unrelated"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Offline installer checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Limit exit cleanup to private directories created by this run. Keep optional helper scratch space inside the download directory."
resolution: "A recording double observes only installer-owned paths during a failed verification. In sh, bash and dash a termination during staging stops with status 130, cleans both directories and preserves the existing command."
impact: fix
resolved_by:
  intent: "itd-2612281445248811"
  spec: "spc-2612281448023186"
---

Installer cleanup can include unrelated paths inherited from the parent shell, putting files outside the installation at risk even after a failed release check.
