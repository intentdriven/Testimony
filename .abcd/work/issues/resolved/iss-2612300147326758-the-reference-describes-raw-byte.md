---
schema_version: 1
id: "iss-2612300147326758"
slug: "the-reference-describes-raw-byte"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "docs/reference/session-directory.md"
remedy: "Describe the exact comparison rules for a cited speech substring and a complete rationale quote."
resolution: "Document single-utterance substring matching and whole rationale matching after cleaning both sides. Production ingestion confirmed matching across tab and space."
impact: fix
---

The reference describes raw byte comparisons for quotes even though matching uses cleaned display text.
