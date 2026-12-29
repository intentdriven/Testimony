---
id: spc-2612281448085519
slug: a-compact-session-summary-shows-alice
intent: itd-2612281446385526
origin: researcher-authored
production_mode: hand-written
---
# See the next action and review evidence in the terminal

## Summary

Design selected on 28 December 2026. The acceptance criteria belong to [itd-2612281446385526](../../intents/shipped/itd-2612281446385526-a-compact-session-summary-shows-alice.md).

## Stop conditions

Stop before changing existing non-interactive output, accepting by default, adding dependencies, introducing another library or starting capture without an explicit command.

## Design

### Offer a small terminal surface beside the browser

Use the interactive start view, a scriptable read-only status command and a line-based guided review. Give one command to run, preserve complete evidence and leave human review explicit. The [terminal design](../../plans/2026-12-28-terminal-interface.md) fixes the layout, key meanings and stream contracts.

## Footprint

- packages: internal/cli, internal/review, cmd/testimony, internal/drafttests, internal/coderefs, internal/session
- tests: Derive read-only session status and one next step, Render a compact start view and summary, Guide existing reviews inline.

## Steps

1. Derive read-only session status and one next step
   - packages: internal/cli, internal/review
   - tests: Cover absent, incomplete, busy and damaged sessions as well as the sample, counts after decisions and commands containing spaces.
   - needs: none
2. Render a compact start view and summary
   - packages: internal/cli, cmd/testimony
   - tests: Check 40- and 52-column layouts, plain output, redirected streams and the real entry point. Keep commands intact.
   - needs: 1
3. Guide existing reviews inline
   - packages: internal/review, internal/drafttests, internal/coderefs, internal/session
   - tests: Exercise help, back, skip, EOF, refusal and explicit save for each queue. Run a terminal trial against disposable data.
   - needs: 2
