---
schema_version: 1
id: "iss-2612281622441916"
slug: "proposals-copied-from-a-different"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/review/review.go"
remedy: "Compare the session on a draft or reference with the current manifest before displaying or reviewing the file."
resolution: "The common session check rejects misplaced records in both queues and the CLI forwards the loaded manifest. TestForeignSessionProposals and TestStatusRefusesProposalsFromAnotherSession cover the render, review and summary paths."
impact: fix
resolved_by:
  intent: "itd-2612281445295177"
  spec: "spc-2612281448053288"
---

Proposals copied from a different session can appear in status and render under the current participant. Decisions then append to a study with a different session ID.
