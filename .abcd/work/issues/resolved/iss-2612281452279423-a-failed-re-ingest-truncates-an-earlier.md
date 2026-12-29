---
schema_version: 1
id: "iss-2612281452279423"
slug: "a-failed-re-ingest-truncates-an-earlier"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Reliability review, 27 December 2026, item 1"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/session/records_test.go"
remedy: "Stage every record and replace the old file only after complete success."
resolution: "Findings, test drafts and references publish only after a complete staged write. The existing 549 bytes survive unchanged. A failed initial write leaves no output. Checked by `TestCommitRecordsKeepsPriorFileOnWriteError`."
impact: fix
related_intents: [itd-2612281445295177]
---

A failed re-ingest truncates an earlier answer. A file-size limit reduces a 549-byte findings file to zero bytes. A failed first ingest leaves an empty file.
