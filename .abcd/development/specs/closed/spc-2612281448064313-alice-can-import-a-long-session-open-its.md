---
id: spc-2612281448064313
slug: alice-can-import-a-long-session-open-its
intent: itd-2612281445307644
origin: researcher-authored
production_mode: hand-written
---
# Work through long recordings without repeatedly scanning the session

## Summary

Retrospective plan for the local changes based on `d48237e`. The acceptance criteria belong to [itd-2612281445307644](../../intents/shipped/itd-2612281445307644-alice-can-import-a-long-session-open-its.md).

## Stop conditions

Reject a gain that changes evidence or depends on skipping validation. Keep slower cases and measurement limitations in the comparison.

## Design

### Do work in proportion to the evidence used

Interleave already ordered streams and retain a general sort for exchanged data. Use monotone window indices for the report and bounded indexed lookups for overlapping requests. Reuse checked encodings, limit scratch buffers and avoid reading source text beyond a requested preview. Record timing and allocation deltas with the workload and toolchain.

## Footprint

- packages: internal/cli, internal/timeline, internal/report, internal/session, internal/tail, internal/demo, internal/cast, internal/transcribe, internal/drafttests, internal/coderefs, internal/analyze, internal/review
- tests: Measure the baseline and compare the public output, Reduce repeated parsing and copying, Reuse sorted evidence and bound source previews.

## Steps

1. Measure the baseline and compare the public output
   - packages: internal/cli, internal/timeline, internal/report
   - tests: Alternate equivalent fixtures, verify merged rows and compare report layouts before interpreting timings.
   - needs: none
2. Reduce repeated parsing and copying
   - packages: internal/session, internal/tail, internal/demo, internal/cast, internal/transcribe
   - tests: Measure decoder allocations, batch writes, diagnostic retention and early rejection at the limit.
   - needs: 1
3. Reuse sorted evidence and bound source previews
   - packages: internal/drafttests, internal/coderefs, internal/analyze, internal/review
   - tests: Compare independently computed windows, accepted plans, reference previews and allocations on large synthetic sessions.
   - needs: 2
