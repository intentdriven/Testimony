---
id: spc-2612290949110170
slug: alice-opens-testimony-on-this-computer
intent: itd-2612290948225168
origin: researcher-authored
production_mode: hand-written
---
# Start and review a local session at a comfortable size

## Summary

The [interface intent](../../intents/shipped/itd-2612290948225168-alice-opens-testimony-on-this-computer.md) covers the first visit, library, session, playback, review and capture dialogs. The same executable serves the interface on the same computer. The baseline includes a 320-pixel window with a 380-pixel welcome screen and a 19-pixel import disclosure.

## Stop conditions

Stop before implementing the visual layout without the maintainer’s choice. Stop on a new dependency, a non-local request, a lost recording or verdict, a disclosure of private evidence, an unsolicited change to the session format or a failure of the agreed checks. Do not publish or release.

## Design

Use the supplied design guide and earlier mock-ups to distinguish controls from reading surfaces. Keep the system typeface, handle display preferences and give states words as well as colour. Treat the public inspiration as a reference for spacing, depth and hierarchy. No external assets or fonts enter the executable. The local sample provides the example text. Keep the existing import, playback, analysis and review contracts.

## Footprint

- packages: internal/webui/assets, internal/webui, internal/webui/testdata/browser, internal/sample
- tests: Start locally, locate the evidence, use the keyboard, recover a recording and compare display sizes.

## Steps

1. Measure the existing interface and agree the direction
   - packages: internal/webui/assets, internal/webui/testdata/browser
   - tests: Record text contrast, target sizes, narrow views, focus, keyboard operation and the cost of opening a finding. Compare the welcome, library and review layouts.
   - needs: none
2. Apply the chosen design to all existing entry points
   - packages: internal/webui/assets, internal/webui, internal/sample
   - tests: Exercise the initial view, existing library, sample, playback, search, findings, decisions, export, setup and capture paths. Keep an interrupted recording downloadable.
   - needs: 1
3. Check the result in the embedded application
   - packages: internal/webui/testdata/browser, internal/webui, cmd/testimony
   - tests: Compare light, dark, narrow, enlarged and reduced-motion states. Check the sample with no helpers. Compare local speech timing and reports with the CLI and retain the full test and race checks.
   - needs: 2
