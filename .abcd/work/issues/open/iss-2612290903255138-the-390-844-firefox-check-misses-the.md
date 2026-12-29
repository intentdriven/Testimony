---
schema_version: 1
id: "iss-2612290903255138"
slug: "the-390-844-firefox-check-misses-the"
severity: "minor"
category: "observation"
source: "impl-review"
found_during: "Local browser playback and capture checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/testdata/browser/browser_test.go"
remedy: "Distinguish browser startup, app loading, playback and exit when a deadline is missed. Keep the time limits fixed and retain the original failures alongside independent media regressions."
---

The 390 × 844 Firefox check misses the six-second playback deadline once. Two separate launches reach the 50-second process limit. At least one of those launches has no sample session yet. The original cause is unconfirmed.
