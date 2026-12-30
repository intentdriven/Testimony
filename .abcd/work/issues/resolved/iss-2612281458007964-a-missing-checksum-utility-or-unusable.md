---
schema_version: 1
id: "iss-2612281458007964"
slug: "a-missing-checksum-utility-or-unusable"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Independent intent comparison, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Preflight the required utility and the destination before any transfer."
related_intents: [itd-2612281445248811]
resolution: "The installer checks required utilities, checksum options and the first existing parent directory before fetching. Offline marker tests confirm no request occurs on preflight failure."
impact: fix
resolved_by:
  intent: "itd-2612281445248811"
  spec: "spc-2612281448023186"
---

A missing checksum utility or unusable parent directory can be detected only after a download.
