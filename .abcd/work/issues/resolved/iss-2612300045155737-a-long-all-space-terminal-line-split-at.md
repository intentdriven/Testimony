---
schema_version: 1
id: "iss-2612300045155737"
slug: "a-long-all-space-terminal-line-split-at"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cast/coalesce.go"
remedy: "Only publish the split pieces of a line if that logical line has content. Discard a wholly blank line and preserve both prior files on refusal."
resolution: "The 4 MiB all-space CLI case refuses replacement and retains both files byte-for-byte. Tests cover a blank prefix at the file limit, nonblank continuations and the final newline."
impact: fix
---

A long all-space terminal line split at the JSONL budget can replace earlier archive and interaction files even though there is no usable output.
