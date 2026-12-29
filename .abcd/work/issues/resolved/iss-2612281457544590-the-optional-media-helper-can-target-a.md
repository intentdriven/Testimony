---
schema_version: 1
id: "iss-2612281457544590"
slug: "the-optional-media-helper-can-target-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Installation and local interface review, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Match the Linux target and check compatibility before offering an Intel helper on Apple Silicon."
resolution: "Platform fixtures cover Linux selection and both Mac compatibility outcomes."
impact: fix
related_intents: [itd-2612281445248811]
---

The optional media helper can target a different CPU from the main executable.
