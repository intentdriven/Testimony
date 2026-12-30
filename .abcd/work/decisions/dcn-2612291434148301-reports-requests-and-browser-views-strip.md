---
id: dcn-2612291434148301
slug: reports-requests-and-browser-views-strip
date: 2026-12-29
door: two-way
risk: low
reverse: "Remove the display projection without migrating any stored data."
files: ["internal/timeline/display.go", "internal/webui/library.go"]
---
2026-12-29 — Reports, requests and browser views strip complete CSI formatting from each terminal output record at display time. The original cast, interactions and timeline remain unchanged.
