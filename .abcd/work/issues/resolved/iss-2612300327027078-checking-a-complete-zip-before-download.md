---
schema_version: 1
id: "iss-2612300327027078"
slug: "checking-a-complete-zip-before-download"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/export.go"
remedy: "Validate the manifest and every timeline row on the ZIP preflight, keep the recording-only and inventory checks, and assemble the Markdown only on download."
resolution: "The built CLI scans the timeline and skips Markdown formatting for ZIP HEAD. Fifteen cases match HEAD and GET status on both builds, including malformed, oversized, and changed files. Three completed ZIPs and their reports match byte for byte. Median peak resident memory across eight paired runs with 48,000 rows drops from 34.9 to 16.4 MiB. Median preflight time falls from 92.45 to 72.25 ms."
impact: fix
---

Checking a complete ZIP before download formats an entire Markdown report and then drops it. The CLI coverage trace on the HEAD request runs both timeline and findings formatting. The GET repeats that work for the same session.
