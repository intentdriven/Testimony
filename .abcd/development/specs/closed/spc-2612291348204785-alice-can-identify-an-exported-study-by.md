---
id: spc-2612291348204785
slug: alice-can-identify-an-exported-study-by
intent: itd-2612291348207288
origin: researcher-authored
production_mode: hand-written
---
# Choose a report or the complete session

## Summary

The [export intent](../../intents/shipped/itd-2612291348207288-alice-can-identify-an-exported-study-by.md) addresses ambiguous names and files which are difficult to locate beside the report.

## Stop conditions

Stop on inclusion of unrelated data, a download before an explicit choice, an external transfer, a dependency or a change to the original recordings. Keep the command-line report scriptable.

## Design

Use a native dialog and an explicit choice. Build a preview of recognised files, check the selection is current and stream the ZIP locally. Render the report from the same code path in each interface. Keep its links portable. For a recording with no timeline, present the same choice and render session details and recording links without computed counts or duration. An existing malformed timeline remains an error.

## Footprint

- packages: internal/webui, internal/report, internal/webui/assets, internal/webui/testdata/browser
- tests: Compare downloads and check extracted files and privacy boundaries.

## Steps

1. Prepare the two outputs
   - packages: internal/report, internal/webui
   - tests: Exercise links, names, membership, stale preview, original bytes and interrupted delivery. Test an audio-only recording and a screen recording before transcription. Confirm byte equality, the absence of writes and refusal of a damaged timeline.
   - needs: none
2. Ask before download
   - packages: internal/webui/assets, internal/webui/testdata/browser
   - tests: Exercise both downloads, cancellation, mobile layouts, error handling and the raw-data warning.
   - needs: 1
