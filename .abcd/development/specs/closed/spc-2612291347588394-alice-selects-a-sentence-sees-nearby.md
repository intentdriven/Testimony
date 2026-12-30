---
id: spc-2612291347588394
slug: alice-selects-a-sentence-sees-nearby
intent: itd-2612291347570955
origin: researcher-authored
production_mode: hand-written
---
# See what happened while a participant spoke

## Summary

The [review intent](../../intents/shipped/itd-2612291347570955-alice-selects-a-sentence-sees-nearby.md) joins the selected speech interval to the existing local evidence. Optional display capture uses the browser’s own source chooser. No click is replayed against a live page.

## Stop conditions

Stop on a new dependency, automatic display capture, capture of personal information during tests, an external media request, loss of an existing recording or unintended mutation of original evidence. Keep all work local.

## Design

Present bounded event lists with exact links to the timeline. Reuse the report window. Record the chosen screen surface and microphone separately with a shared start and keep the microphone usable without video. Use local media and an explicit play action. Handle an unsupported picker or codec, interruption and incomplete saves.

## Footprint

- packages: internal/webui, internal/webui/assets, internal/webui/testdata/browser, internal/session, internal/cli
- tests: Target synthetic sessions and a browser-created video. Test byte ranges, display choices and event identities.

## Steps

1. Connect the selected sentence to actions
   - packages: internal/webui, internal/webui/assets
   - tests: Check boundaries, coincident times, filtering, paging and a jump to terminal text.
   - needs: none
2. Save and reopen a local video
   - packages: internal/webui, internal/session, internal/cli
   - tests: Validate supported media, limits, failed writes, restricted file access and playback after reopening.
   - needs: 1
3. Check review playback
   - packages: internal/webui/assets, internal/webui/testdata/browser
   - tests: Record a changing synthetic surface alongside narration. Verify non-zero seek, clip end, stop, cancellation and recovery.
   - needs: 2
