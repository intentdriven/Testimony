---
schema_version: 1
id: "iss-2612290916410614"
slug: "an-unusable-temporary-directory-ends"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Offline installer checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Explain how to check TMPDIR and available space before any download. Include the source command for the selected destination."
resolution: "With a missing temporary parent, the offline installer names TMPDIR and stops before announcing a download. Optional helper scratch failures still leave a working installation."
impact: fix
resolved_by:
  intent: "itd-2612281445248811"
  spec: "spc-2612281448023186"
---

An unusable temporary directory ends installation without explaining how to correct the location or try a source build.
