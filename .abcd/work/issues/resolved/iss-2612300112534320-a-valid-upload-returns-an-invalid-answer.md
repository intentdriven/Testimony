---
schema_version: 1
id: "iss-2612300112534320"
slug: "a-valid-upload-returns-an-invalid-answer"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/analysis.go"
remedy: "Return a busy-session conflict on contention and keep validation errors distinct."
resolution: "Return HTTP 409 and retry guidance during a merge. The same answer succeeds after unlock in the regression and live server checks."
impact: fix
---

A valid upload returns an invalid answer message when a merge is still in progress. The identical answer succeeds at once after the session unlocks.
