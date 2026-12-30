---
schema_version: 1
id: "iss-2612300219006105"
slug: "the-browser-rejects-missing-revisions"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/review/review.go"
remedy: "Require the expected revision before a guarded review can append, including direct package calls."
resolution: "A direct call with an empty revision returns a stale review error without appending. Read-only and missing files retain the existing browser diagnostics."
impact: fix
---

The browser rejects missing revisions, but an empty revision passed to the underlying review helper silently disables revision checking and writes a decision.
