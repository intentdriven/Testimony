---
schema_version: 1
id: "iss-2612292321379834"
slug: "both-recognition-engines-read-the-entire"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/whispercpp.go"
remedy: "Apply the bounded regular-file reader before parsing each engine result and preserve existing evidence on failure."
resolution: "Both engines use bounded regular-file reads with a 64 MiB ceiling for metadata. Synthetic linked and oversized outputs fail without replacing prior evidence."
impact: fix
---

Both recognition engines read the entire result file without checking its type or size. A linked or oversized result can read unrelated data or exhaust memory.
