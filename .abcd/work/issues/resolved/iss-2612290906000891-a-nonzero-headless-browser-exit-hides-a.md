---
schema_version: 1
id: "iss-2612290906000891"
slug: "a-nonzero-headless-browser-exit-hides-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local browser playback and capture checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/testdata/browser/browser_test.go"
remedy: "Report the process failure, the latest fixed request checkpoint and any completed page assertion. Keep all time limits and test failures."
resolution: "A loopback fixture posts a failed check and exits with status 23. It reproduces the lost assertion before the change. The harness reports both the assertion and exit status with the result checkpoint after the change."
impact: internal
resolved_by:
  intent: "itd-2612281446379396"
  spec: "spc-2612281448080445"
---

A nonzero headless browser exit hides a failure the page has already reported, making playback and startup failures difficult to distinguish.
