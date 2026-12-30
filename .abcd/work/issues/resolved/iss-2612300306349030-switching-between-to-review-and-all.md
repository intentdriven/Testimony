---
schema_version: 1
id: "iss-2612300306349030"
slug: "switching-between-to-review-and-all"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/findings.js"
remedy: "Preserve matching cards and the pending choice through filter changes. A saved verdict or a changed import must still refresh the affected card."
resolution: "The sample keeps the same duplicate chooser and target when switching between All and To review. A real browser saves the duplicate, revises it, reloads the session, and shows the correct remaining queue."
impact: fix
---

Switching between To review and All closes the duplicate picker and forgets the unsaved target even when the same finding remains visible.
