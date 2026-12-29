---
schema_version: 1
id: "iss-2612290939433759"
slug: "expanding-one-finding-replaces-the"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Browser evidence review and responsive interface checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/findings.js"
remedy: "Open the selected card and close the previous card in place. Rebuild the list when its data or filter changes."
resolution: "Seven successive selections in a synthetic 500-finding session each retain all 500 cards. The desktop and compact browser tests check queue identity, disclosure state, focus and saving."
impact: fix
resolved_by:
  intent: "itd-2612281446379396"
  spec: "spc-2612281448080445"
---

Expanding one finding replaces the entire review queue, including the focused button and every unaffected card.
