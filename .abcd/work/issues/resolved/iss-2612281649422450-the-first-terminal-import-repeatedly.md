---
schema_version: 1
id: "iss-2612281649422450"
slug: "the-first-terminal-import-repeatedly"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cast/cast.go"
remedy: "Use the bounded merged byte estimate when reserving the fresh output buffer."
resolution: "TestFirstImportReservesInteractionBuffer covers plain and coloured output. A fresh 256-row rewrite uses 421,112 bytes against 591,306."
impact: fix
resolved_by:
  intent: "itd-2612281445307644"
  spec: "spc-2612281448064313"
---

The first terminal import repeatedly grows a buffer despite already having a size estimate for the interaction text.
