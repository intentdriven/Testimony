---
schema_version: 1
id: "iss-2612300203111701"
slug: "a-cancelled-report-or-zip-export-keeps"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/export.go"
remedy: "Propagate cancellation to report scanning and rendering, release the locks, and stop preparing ZIP data before sending anything."
resolution: "Stop scans, event formatting, and archive preparation on cancellation. Six live report and ZIP interruptions release the session before the next request. Complete downloads match the baseline byte for byte."
impact: fix
---

A cancelled report or ZIP export keeps the session locked while it renders the whole report. Reopening Export during that work returns busy even though the reviewer has closed the download.
