---
schema_version: 1
id: "iss-2612300111339723"
slug: "the-accepted-test-plan-repeats-shared"
severity: "major"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/drafttests/render.go"
remedy: "Use the shared 64 MiB document limit, stop rendering on first overflow, and leave existing files intact."
resolution: "Bound rendered plans at 64 MiB. With 65 drafts repeating a 1 MiB field the CLI rejects the expanded document and preserves the existing output. The normal sample matches its golden file."
impact: fix
---

The accepted test plan repeats shared finding fields without the document size check. Sixty-five drafts citing one imported category produce 68,175,517 bytes and replace a prior plan.
