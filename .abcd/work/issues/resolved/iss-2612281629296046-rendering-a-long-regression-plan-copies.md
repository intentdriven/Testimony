---
schema_version: 1
id: "iss-2612281629296046"
slug: "rendering-a-long-regression-plan-copies"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/drafttests/render.go"
remedy: "Sort references to the drafts and reserve modest output space for accepted cases."
resolution: "The 750-draft command trial produces the same 213,901-byte plan. Paired benchmarks measure a median allocation of 2,652,059 bytes against 3,716,062."
impact: fix
resolved_by:
  intent: "itd-2612281445307644"
  spec: "spc-2612281448064313"
---

Rendering a long regression plan copies entire drafts during sorting and repeatedly grows the Markdown buffer.
