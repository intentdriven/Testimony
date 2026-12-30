---
schema_version: 1
id: "iss-2612281458019603"
slug: "a-staged-version-mismatch-omits-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Independent intent comparison, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Offer a source build that honours the chosen directory while preserving the working binary."
related_intents: [itd-2612281445248811]
resolution: "A mismatched staged executable preserves the prior installation and offers a source command for the selected directory. The offline fixture exercises the command with a stub toolchain."
impact: fix
resolved_by:
  intent: "itd-2612281445248811"
  spec: "spc-2612281448023186"
---

A staged version mismatch omits the alternative installation command.
