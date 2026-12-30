---
schema_version: 1
id: "iss-2612292357035829"
slug: "each-draft-or-code-reference-that-names"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/drafttests/ingest.go"
remedy: "Normalise the expected value once per answer, compare fully and limit both displayed names in each diagnostic."
resolution: "Both validators reuse the expected normalised identifier and bound the display in mismatch errors. A 64 KiB name produces a diagnostic shorter than 512 bytes in both regression tests."
impact: fix
---

Each draft or code reference that names the wrong session repeats and normalises the full manifest session name. A large name multiplies across an answer.
