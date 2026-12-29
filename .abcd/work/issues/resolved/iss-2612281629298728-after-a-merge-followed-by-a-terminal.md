---
schema_version: 1
id: "iss-2612281629298728"
slug: "after-a-merge-followed-by-a-terminal"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/status.go"
remedy: "Distinguish newer evidence from the saved timeline without changing files or overwriting hand-edited evidence."
resolution: "Status compares newer speech and interaction records under the pipeline lock. A real cast import leads to a manual merge and then five reported events. Re-importing the same evidence keeps the report suggestion. Regression tests verify that status leaves timeline contents and timestamps intact."
impact: fix
resolved_by:
  intent: "itd-2612281446385526"
  spec: "spc-2612281448085519"
---

After a merge followed by a terminal import, status suggests rendering the old timeline. A real trial shows zero events in the report while five imported events are available.
