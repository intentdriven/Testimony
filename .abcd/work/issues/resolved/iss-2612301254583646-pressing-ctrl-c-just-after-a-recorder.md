---
schema_version: 1
id: "iss-2612301254583646"
slug: "pressing-ctrl-c-just-after-a-recorder"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Release preparation for v0.5.0: changes listed in the changelog without a record"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/record/record.go"
remedy: "Check whether the recorder had already exited before the interrupt."
resolution: "record says that capture ended early."
impact: fix
---

Pressing Ctrl+C just after a recorder has stopped by itself reports a clean recording, or blames a permission prompt.
