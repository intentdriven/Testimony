---
schema_version: 1
id: "iss-2612302109599591"
slug: "installer-test-fails-on-macos"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "Adding a preflight"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/tests/installer.sh"
remedy: "Take the slash off the end of the temporary folder in the test."
resolution: "The test takes the slash off the end of the temporary folder."
impact: internal
resolved_by:
  commit: "3b4769dae4657087a0a9bf02f9ce0c761e17e591"
---

The offline installer test fails on macOS with 33 errors. macOS ends the path of its temporary folder with a slash, so the test builds paths with two slashes and compares them with paths that have one. CI runs it on Linux only and does not see this. The installer itself is not at fault.
