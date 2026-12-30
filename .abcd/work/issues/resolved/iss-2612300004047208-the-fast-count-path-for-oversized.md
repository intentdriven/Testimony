---
schema_version: 1
id: "iss-2612300004047208"
slug: "the-fast-count-path-for-oversized"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/session/answer.go"
remedy: "Validate the element type during counting so unexpected objects and nested lists stop at the same boundary as ordinary lists."
resolution: "The bounded counter rejects non-string containers and numbers immediately. Tests for oversized mixed lists failed with the metadata counter and pass with typed counting."
impact: fix
---

The fast count path for oversized evidence and step lists admits structured elements to duplicate-field checking. Their schema requires plain strings.
