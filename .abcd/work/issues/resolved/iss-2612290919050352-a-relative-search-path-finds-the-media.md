---
schema_version: 1
id: "iss-2612290919050352"
slug: "a-relative-search-path-finds-the-media"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Offline installer checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Use the same second-directory executable check for Testimony and optional tools, then prefer an accessible user-local installation if necessary."
resolution: "The test launches from the parent of a relative helper directory. The printed export resolves the selected Testimony and all three helpers from another directory, including a quote and spaces in the path."
impact: fix
resolved_by:
  intent: "itd-2612281445248811"
  spec: "spc-2612281448023186"
---

A relative search path finds the media and recognition commands during installation but loses them after a directory change. The suggested export omits the needed helper directory.
