---
schema_version: 1
id: "iss-2612281622471562"
slug: "an-interactive-decision-can-silently"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/review/review.go"
remedy: "Check that the target is still pending at append time. Keep corrections through explicit identifiers available."
resolution: "TestInteractiveReviewProtectsNewDecisions exercises all three record families with ordinary and guided input plus unrelated decisions. A real terminal trial keeps the intervening rejection. A subsequent correction by ID succeeds."
impact: fix
resolved_by:
  intent: "itd-2612281445295177"
  spec: "spc-2612281448053288"
---

An interactive decision can silently override a decision made by another reviewer while the original prompt is open.
