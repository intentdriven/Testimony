---
id: dcn-2612291434141529
slug: export-asks-for-a-standalone-markdown
date: 2026-12-29
door: two-way
risk: low
reverse: "Disable the ZIP routes and choice while retaining the report and all evidence on disk."
files: ["internal/webui/export.go", "internal/report/report.go", "internal/webui/assets/export.js"]
---
2026-12-29 — Export asks for a standalone Markdown report or a complete ZIP on each download. The ZIP includes the fresh report, recognised raw evidence and decisions only after a private-file warning and an inventory check. Nothing is published.
