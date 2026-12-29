---
schema_version: 1
id: "iss-2612292334365899"
slug: "repeated-evidence-windows-in-test"
severity: "major"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/drafttests/window.go"
remedy: "Limit generated requests and issue drafts to 64 MiB while building. Reject the full document with guidance and leave the destination untouched."
resolution: "A bounded document builder stops at 64 MiB and discards incomplete output. CLI regressions reuse a large event across overlapping findings, verify actionable errors, and check the existing destination byte for byte."
impact: fix
---

Repeated evidence windows in test drafting, code mapping and issue drafts can multiply one event into extremely large text and exhaust memory.
