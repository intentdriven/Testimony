---
id: spc-2612281448055451
slug: speech-clicks-and-terminal-output-follow
intent: itd-2612281445293471
origin: researcher-authored
production_mode: hand-written
---
# Keep speech and events aligned from capture to issue drafts

## Summary

Retrospective plan for the local changes based on `d48237e`. The acceptance criteria belong to [itd-2612281445293471](../../intents/shipped/itd-2612281445293471-speech-clicks-and-terminal-output-follow.md).

## Stop conditions

Stop if the same window changes membership between consumers or an unaligned word acquires a time.

## Design

### Align every evidence window to one origin

Compute offsets relative to the recorded epoch before converting units. Keep an exact path for microsecond-representable values and a finer path otherwise. Distinguish a missing alignment from zero. Use inclusive bounds in both report and drafting and one signed display clock throughout review.

## Footprint

- packages: internal/transcribe, internal/cast, internal/timeline, internal/report, internal/drafttests, internal/coderefs, internal/session
- tests: Convert media and cast clocks, Join evidence with shared bounds.

## Steps

1. Convert media and cast clocks
   - packages: internal/transcribe, internal/cast
   - tests: Check fractional offsets, decimal ties and both sides of grouping thresholds.
   - needs: none
2. Join evidence with shared bounds
   - packages: internal/timeline, internal/report, internal/drafttests, internal/coderefs, internal/session
   - tests: Test endpoints, missing alignments, signed labels, identical times and first-match ownership.
   - needs: 1
