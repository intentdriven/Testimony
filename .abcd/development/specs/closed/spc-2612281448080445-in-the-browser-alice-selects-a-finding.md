---
id: spc-2612281448080445
slug: in-the-browser-alice-selects-a-finding
intent: itd-2612281446379396
origin: researcher-authored
production_mode: hand-written
---
# Review a finding alongside its quote and export the report

## Summary

Retrospective plan for the local changes based on `d48237e`. The acceptance criteria belong to [itd-2612281446379396](../../intents/shipped/itd-2612281446379396-in-the-browser-alice-selects-a-finding.md).

## Stop conditions

Stop if a stale tab can overwrite a decision or if the report diverges from CLI output on the same session.

## Design

### Follow a citation through to the report

Preserve evidence IDs through the search and paging projections. Wait for media metadata before seeking, clamp requests to playable ranges and keep selection legible on narrow screens. Exchange analysis through the existing validated answer path. Check the revision before appending a decision and render the report on demand.

## Footprint

- packages: internal/webui/assets, internal/webui, internal/review, internal/report
- tests: Present search, filters and playback by evidence ID, Exchange analysis, review and export through the shared pipeline.

## Steps

1. Present search, filters and playback by evidence ID
   - packages: internal/webui/assets, internal/webui
   - tests: Check tied timestamps, paged quotes, late media metadata, focus and narrow screens.
   - needs: none
2. Exchange analysis, review and export through the shared pipeline
   - packages: internal/webui, internal/review, internal/report
   - tests: Check an invalid answer, a stale tab, slow responses and byte-identical reports after review.
   - needs: 1
