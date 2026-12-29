---
schema_version: 1
id: "iss-2612281703381508"
slug: "a-cli-writer-can-commit-a-verdict-after"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/library.go"
remedy: "Recheck the displayed history under the same append lock as other writers, returning a conflict on change."
resolution: "TestBrowserReviewRechecksRevisionUnderAppendLock reproduces a successful stale write and verifies the conflict response. TestRecordVerdictRequiresDisplayedRevision covers the exact stale snapshot independently of scheduling. A refreshed correction remains possible."
impact: fix
resolved_by:
  intent: "itd-2612281445295177"
  spec: "spc-2612281448053288"
---

A CLI writer can commit a verdict after the browser checks the displayed revision but before it appends. The browser then returns success and overwrites the newer judgement.
