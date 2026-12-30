---
id: spc-2612281448078386
slug: alice-records-narration-in-the-browser
intent: itd-2612281446377500
origin: researcher-authored
production_mode: hand-written
---
# Record, import and recover audio in the local browser

## Summary

Retrospective plan for the local changes based on `d48237e`. The acceptance criteria belong to [itd-2612281446377500](../../intents/shipped/itd-2612281446377500-alice-records-narration-in-the-browser.md).

## Stop conditions

Stop if an invalid import appears in the library, or a failed save discards recoverable audio from the current tab.

## Design

### Retain a usable local recording

Convert captured or decoded samples to the ordinary mono WAV representation. Keep a recovery copy until the server has accepted the save. Preserve canonical input where possible. Treat the optional transcript, event log, origin and offset as a single new session and publish only after validation.

## Footprint

- packages: internal/webui/assets, internal/webui, internal/session
- tests: Capture and recover a recording, Import media and timed evidence.

## Steps

1. Capture and recover a recording
   - packages: internal/webui/assets, internal/webui
   - tests: Use a simulated microphone, force an interrupted save and compare the recovery WAV and the saved file.
   - needs: none
2. Import media and timed evidence
   - packages: internal/webui, internal/session
   - tests: Check canonical WAV round trips, stereo conversion, missing inputs, positive and negative offsets, and seek requests.
   - needs: 1
