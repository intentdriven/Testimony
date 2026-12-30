---
id: dcn-2612300106566352
slug: recheck-the-timeline-or-findings-at
date: 2026-12-30
door: two-way
risk: low
reverse: "Replace the file identity and review checks with equivalent validation against the current evidence under the same publication locks."
files: ["internal/session/records.go", "internal/analyze/ingest.go", "internal/drafttests/ingest.go", "internal/coderefs/ingest.go"]
---
2026-12-30 — Recheck the timeline or findings at publication. Keep the input file open across a model answer without locking the session while waiting for a terminal or browser upload. A changed source requires checking the answer again.
