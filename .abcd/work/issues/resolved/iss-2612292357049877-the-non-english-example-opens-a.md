---
schema_version: 1
id: "iss-2612292357049877"
slug: "the-non-english-example-opens-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "docs/how-to/use-the-local-interface.md"
remedy: "Use the multilingual model the preceding steps actually install."
resolution: "The French launch example uses large-v3-turbo, the multilingual model in the linked instructions. The CLI and guide agree on its filename and command."
impact: fix
---

The non-English example opens a different speech model from the one the linked guide downloads.
