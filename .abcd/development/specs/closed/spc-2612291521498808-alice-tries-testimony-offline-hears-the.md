---
id: spc-2612291521498808
slug: alice-tries-testimony-offline-hears-the
intent: itd-2612291521091125
origin: researcher-authored
production_mode: hand-written
---
# Hear and watch an offline sample

## Summary

The [sample intent](../../intents/shipped/itd-2612291521091125-alice-tries-testimony-offline-hears-the.md) connects a spoken observation to a recorded action in a reusable offline session.

## Stop conditions

Stop on a new dependency, raw participant content, permissions, a runtime download, an overwrite of an existing recording or a mismatch between the timeline and the example. Keep development tools local. No release, commit or push.

## Design

Render the ten existing sentences and the mock’s actions on their original clock. Include only the finished media and the example inputs in the binary. Use the existing atomic sample creator, report and browser player. Describe audio and video availability next to playback with visible and accessible labels.

## Footprint

- packages: examples, internal/sample, internal/cli, internal/webui, internal/webui/assets, internal/webui/testdata/browser
- tests: Read the media from a real session, open a complete export and exercise playback at the chosen sentence and with missing media.

## Steps

1. Build the two local recordings
   - packages: examples, internal/sample
   - tests: Measure duration and speech intervals, verify the video seek points, compare the exact files in a new sample and check interrupted creation.
   - needs: none
2. Connect the welcome and workspace
   - packages: internal/cli, internal/webui, internal/webui/assets
   - tests: Check the invitation, playback states, related clicks, report links and media requests without any installed speech tools.
   - needs: 1
3. Review from the production entry point
   - packages: cmd/testimony, internal/webui/testdata/browser
   - tests: Open a sample, seek to Save, check the narration with video and confirm that the silent path remains usable in other sessions.
   - needs: 2
