---
schema_version: 1
id: "iss-2612281740553700"
slug: "the-simulated-short-write-test-leaves"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/session/records_test.go"
remedy: "Restore the original limit after the forced partial write and file preservation checks, before the process publishes coverage."
resolution: "The focused coverage check and both full coverage modes complete after the limit is restored. The partial write still returns the expected file size error and preserves the original record file."
impact: internal
resolved_by:
  intent: "itd-2612281445295177"
  spec: "spc-2612281448053288"
---

The simulated short write test leaves its child process under a 512-byte file limit. The assertions succeed but the child cannot finish writing the coverage report.
