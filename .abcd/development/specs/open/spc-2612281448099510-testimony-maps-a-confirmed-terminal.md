---
id: spc-2612281448099510
slug: testimony-maps-a-confirmed-terminal
intent: itd-2609152113364815
origin: researcher-authored
production_mode: hand-written
---
# Testimony maps a confirmed terminal-session finding to the command that produced it

## Summary

Product plan from the existing intent. The acceptance criteria belong to [itd-2609152113364815](../../intents/planned/itd-2609152113364815-testimony-maps-a-confirmed-terminal-session-finding-to-the-c.md).

## Stop conditions

Stop if the command requires unseen keystrokes, archival rereads or unverifiable guesses. Preserve the established web-anchor checks.

## Design

### Map from visible terminal evidence

Identify eligible confirmed findings by cited terminal evidence. Hand the host only the necessary readable output and quote. Validate returned event IDs against that session, then check any proposed source locations and preserve the existing human decision path. Distinguish an observed command from output of unknown origin.

## Footprint

- packages: internal/analyze, internal/coderefs, internal/timeline, internal/review
- tests: Define the terminal evidence contract, Validate and review proposed source references.

## Steps

1. Define the terminal evidence contract
   - packages: internal/analyze, internal/coderefs, internal/timeline
   - tests: Use output-only fixtures plus speech. Keep archival bytes intact, derive display text and preserve IDs.
   - needs: none
2. Validate and review proposed source references
   - packages: internal/coderefs, internal/review
   - tests: Exercise a visible command, unidentifiable output, a missing citation and a changed finding. Validate source paths through the existing resolver.
   - needs: 1
