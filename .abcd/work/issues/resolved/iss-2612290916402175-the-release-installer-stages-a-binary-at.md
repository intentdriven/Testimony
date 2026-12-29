---
schema_version: 1
id: "iss-2612290916402175"
slug: "the-release-installer-stages-a-binary-at"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Offline installer checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Reserve a private directory on the destination filesystem before staging. Verify the command there and rename only the checked executable."
resolution: "A local fixture refuses the staging reservation. Installation stops and leaves an existing command in place. The successful path retains the version and provenance checks."
impact: fix
resolved_by:
  intent: "itd-2612281445248811"
  spec: "spc-2612281448023186"
---

The release installer stages a binary at a reusable file name in the destination. It has no private staging area and can replace a file there without establishing ownership.
