---
schema_version: 1
id: "iss-2612291702132006"
slug: "matching-long-help-rows-hides-valid"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "CLI help and installer review, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Check complete command rows from each binary's own help and exercise both layouts."
resolution: "The installer reads anchored command rows from --help and suggests only supported commands. Native and synthetic archives pass the installer checks."
impact: fix
resolved_by:
  intent: "itd-2612281445248811"
  spec: "spc-2612281448023186"
---

Matching long help rows hides valid setup commands after the command list becomes compact. A wrapped description can look like an open command.
