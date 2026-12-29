---
schema_version: 1
id: "iss-2612281727161031"
slug: "the-browser-copies-a-complete-markdown"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/library.go"
remedy: "Send both rendered documents with byte counts and transfer them in bounded blocks. Compare with the CLI output."
resolution: "TestReportDownloadBoundsWrites reproduces a 540,266-byte write. Five paired loopback checks allocate 31,889,802 bytes for the larger fixture and 51,711,757 against 56,071,429 for the event fixture. Both reports match the CLI."
impact: fix
resolved_by:
  intent: "itd-2612281446379396"
  spec: "spc-2612281448080445"
---

The browser copies a complete Markdown report into a second buffer for download. A report with 14,861,035 bytes uses 46,689,877 allocated bytes including generation and a local transfer. Both document downloads also omit the known size.
