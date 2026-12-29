---
id: spc-2612281448041220
slug: alice-retries-transcription-or-imports-a
intent: itd-2612281445280803
origin: researcher-authored
production_mode: hand-written
---
# Replace a recording or terminal import without losing evidence

## Summary

Retrospective plan for the local changes based on `d48237e`. The acceptance criteria belong to [itd-2612281445280803](../../intents/shipped/itd-2612281445280803-alice-retries-transcription-or-imports-a.md).

## Stop conditions

Stop if a refused input changes existing evidence, or if success leaves a session too large to merge.

## Design

### Keep the old recording until a complete replacement exists

Validate available tools, destinations and clock information before invoking a converter. Stage the converted audio and transcript or the scanned cast and combined interaction stream. Check per-line and aggregate budgets against the unchanged counterpart. Keep recovery material for smaller files until the final large replacement succeeds.

## Footprint

- packages: internal/transcribe, internal/cli, internal/cast, internal/timeline, internal/session
- tests: Check local prerequisites and conversion results, Stage the evidence and check the combined budget, Publish under the shared lock.

## Steps

1. Check local prerequisites and conversion results
   - packages: internal/transcribe, internal/cli
   - tests: Use empty media and models, disabled devices, missing engines and bounded probes. Preserve earlier files on failure.
   - needs: none
2. Stage the evidence and check the combined budget
   - packages: internal/cast, internal/timeline, internal/session
   - tests: Exercise invalid cast tuples, exact byte limits and mixed recordings. Compare original and archived bytes.
   - needs: 1
3. Publish under the shared lock
   - packages: internal/session, internal/transcribe, internal/cast
   - tests: Inject a later publication failure and a concurrent operation. Reopen the earlier files and compare them byte for byte.
   - needs: 2
