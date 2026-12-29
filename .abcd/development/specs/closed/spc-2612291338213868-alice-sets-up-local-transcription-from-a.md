---
id: spc-2612291338213868
slug: alice-sets-up-local-transcription-from-a
intent: itd-2612291337481837
origin: researcher-authored
production_mode: hand-written
---
# Guide local speech setup and keep the workspace in view

## Summary

The [onboarding intent](../../intents/shipped/itd-2612291337481837-alice-sets-up-local-transcription-from-a.md) covers first use, local speech preparation and the workspace controls. The guide uses explicit actions, keeps evidence on this computer and recognises the engine and the model independently.

## Stop conditions

Stop on a new dependency, any automatic install or download, a change to original recordings, a lost action, disclosure of private data, or a command assembled from untrusted session content. No release, commit or push.

## Design

Use the existing welcome, library and recording paths. Keep the example action on the welcome screen. Prefer native controls with consistent spacing. Use smooth movement for the drawer and dialogs with a quieter background and an immediate reduced-motion alternative. Give the guide short steps for installation, a local readiness check, and a way back to the current task. Preserve existing launch options. Keep the storage indicator with the session details in a green pill. Check model availability again when the user picks Check setup, including when a starter model disappears.

## Footprint

- packages: internal/webui, internal/webui/assets, internal/webui/testdata/browser, internal/transcribe
- tests: Check real browser actions and the local command, including errors and a reduced-motion profile.

## Steps

1. Put controls and overlays in context
   - packages: internal/webui/assets, internal/webui/testdata/browser
   - tests: Verify first visit, appearance, library position and motion, focus, dialog contrast, selection menus and compact layouts.
   - needs: none
2. Make speech preparation explicit
   - packages: internal/webui, internal/transcribe, internal/webui/assets
   - tests: Exercise missing, partially configured and ready states. Check copy failure, safe commands, file detection and the route back to the recording.
   - needs: 1
3. Verify the published entry point locally
   - packages: cmd/testimony, internal/webui/testdata/browser
   - tests: Use a disposable recording and local recogniser, compare the evidence and test cancellation and restore after a failed request.
   - needs: 2
