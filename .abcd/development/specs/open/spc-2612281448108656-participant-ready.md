---
id: spc-2612281448108656
slug: participant-ready
intent: itd-5
origin: researcher-authored
production_mode: hand-written
---
# Ready for Real Participants, Not Just Ourselves

## Summary

Product plan from the existing intent. The acceptance criteria belong to [itd-5](../../intents/planned/itd-5-participant-ready.md).

## Stop conditions

Stop before live participant recording, a policy assumption, destructive retirement or schema adoption without approval. This plan makes no claim of legal compliance.

## Design

### Make external study requirements observable

Keep a separate study policy and identity key. Require the permitted consent reference before external participation. Check every derived artefact for pseudonym use, carry uncertain speaker attribution explicitly and preview date-based retention effects before any approved action.

## Footprint

- packages: internal/session, internal/record, internal/webui, internal/transcribe, internal/timeline, internal/report, internal/cli
- tests: Require a consent reference for external participation, Separate speakers and audit pseudonyms, Apply a reviewed retention policy.

## Steps

1. Require a consent reference for external participation
   - packages: internal/session, internal/record, internal/webui
   - tests: Use fictional references for granted, missing and withdrawn permission. Verify identity information stays outside the session and derived outputs.
   - needs: none
2. Separate speakers and audit pseudonyms
   - packages: internal/transcribe, internal/timeline, internal/report
   - tests: Use a labelled two-speaker fixture and measure attribution against the fixture. Preserve ambiguous speaker labels for manual review.
   - needs: 1
3. Apply a reviewed retention policy
   - packages: internal/session, internal/cli
   - tests: Preview expiry for video, keyframes and derived material against a fixed clock. Test the approved action only on disposable fixtures and verify retained files.
   - needs: 2
