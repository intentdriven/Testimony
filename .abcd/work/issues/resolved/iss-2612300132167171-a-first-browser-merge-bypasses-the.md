---
schema_version: 1
id: "iss-2612300132167171"
slug: "a-first-browser-merge-bypasses-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/timeline.go"
remedy: "Keep the refusal to replace an existing timeline. Check the missing timeline destination before reading the evidence and explain which file needs write access."
resolution: "Use the same destination check for the first browser merge. The live read-only test receives 422 with the filename, then 200 after restoring access, and 409 on repeat."
impact: fix
---

A first browser merge bypasses the folder check. It reads the evidence and reports a recording conflict when the session folder is read-only.
