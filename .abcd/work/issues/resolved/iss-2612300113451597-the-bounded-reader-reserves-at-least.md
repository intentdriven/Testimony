---
schema_version: 1
id: "iss-2612300113451597"
slug: "the-bounded-reader-reserves-at-least"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/session/session.go"
remedy: "Allocate a single byte beyond the observed size, retain the read limit when the file grows, and use the existing no-follow open."
resolution: "Limit spare capacity to a single byte and check remaining space without addition overflow. The allocation regression and maximum-integer reader check pass."
impact: fix
---

The bounded reader reserves at least another 512 bytes for a final read on every file. An 87-byte manifest gets a buffer of 640 bytes. The overhead repeats for every library entry.
