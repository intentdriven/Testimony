---
id: spc-2612281541275722
slug: local-speech-timing
intent: itd-2612281446379226
origin: researcher-authored
production_mode: hand-written
---
# Account for the time spent in a parallel local speech trial

## Summary

The [recognition implementation](../closed/spc-2612281448072828-alice-selects-an-installed-speech-engine.md) meets the functional checks for [itd-2612281446379226](../../intents/planned/itd-2612281446379226-alice-selects-an-installed-speech-engine.md). [iss-2612281513055215](../../../work/issues/open/iss-2612281513055215-one-parallel-local-speech-trial-exceeds.md) remains open. The [first trial](../../research/2026-12-28-local-interface-checks.md#test-limits) exceeds a five-second limit shared by page setup, import, speech and display. The evidence does not identify the slow stage. Keep the observation separate from the in-process recognition limit.

## Stop conditions

Stop on lost interactions, clock drift, an unexpected external request or evidence from a participant. Do not loosen a deadline, suppress a failure or repeat a failed check to claim a pass. A successful independent trial alone cannot explain a missed deadline.

## Design

Use disposable profiles with a short synthetic recording and an explicit model file. Measure the same browser actions on one clock and the local recognition request on a second clock. Keep only phase durations, result codes, entry counts and relative evidence times. Pair instrumented trials with the production command and local browser checks. Compare the resulting timeline and report with the same input in isolation. Diagnostic work needs a reproducible cause or enough evidence from a slow run to establish one.

## Footprint

- packages: internal/webui, internal/transcribe, internal/webui/testdata/browser
- tests: Local recognition in independent profiles with timing at the import, recognition and display boundaries.

## Steps

1. Separate waiting time from processing and display
   - packages: internal/webui/testdata/browser, internal/webui
   - tests: Keep the original five-second cumulative observation. Capture page readiness, saved session, request duration, first visible utterance and the selected event. Preserve the timings of a failing run.
   - needs: none
2. Explain the missed deadline and check the responsible stage
   - packages: internal/webui, internal/transcribe
   - tests: Require a direct reproduction or phase evidence establishing the cause. Check cancellation, click retention and report equality and apply a focused regression to the responsible layer.
   - needs: 1
