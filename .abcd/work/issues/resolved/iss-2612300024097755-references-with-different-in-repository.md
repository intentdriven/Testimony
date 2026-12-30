---
schema_version: 1
id: "iss-2612300024097755"
slug: "references-with-different-in-repository"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/coderefs/ingest.go"
remedy: "Reuse the resolved parent for local checks and cache keys, preserving the checked relative spelling in saved references."
resolution: "The alias regression observes one source lookup for two spellings. The CLI preserves all 16 original paths in the multi-alias test."
impact: fix
---

References with different in-repository aliases of the same parent directory rescan one source for each spelling.
