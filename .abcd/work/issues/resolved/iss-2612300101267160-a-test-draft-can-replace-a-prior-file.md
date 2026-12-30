---
schema_version: 1
id: "iss-2612300101267160"
slug: "a-test-draft-can-replace-a-prior-file"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/drafttests/ingest.go"
remedy: "Pin the validated findings file and refuse a changed review before committing test drafts."
resolution: "A live review can complete while an answer is pending. The updated findings file invalidates a draft before it can replace the previous test plan. The two-process CLI check preserves the file byte-for-byte."
impact: fix
---

A test draft can replace a prior file after the reviewer rejects its source finding while the answer is being read.
