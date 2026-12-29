---
id: spc-2612281448102120
slug: reference-capture
intent: itd-4
origin: researcher-authored
production_mode: hand-written
---
# Capture What You Admire in Other People's Apps

## Summary

Product plan from the existing intent. The acceptance criteria belong to [itd-4](../../intents/planned/itd-4-reference-capture.md).

## Stop conditions

Stop before introducing a new dependency, recording a third party or releasing any media. A preference label alone does not satisfy this plan.

## Design

### Collect and retrieve evidence of a preference

Anchor each observation in a local frame at the exact statement. Store the application, pattern, preference, rationale, applicability, quote and frame reference together. Browse by tag and reopen the source observation. Treat optional browser events as enrichment and keep frames private.

## Footprint

- packages: internal/record, internal/timeline, internal/session, internal/analyze, internal/review, internal/report, internal/webui
- tests: Join a private frame to an utterance, Validate preference observations, Retrieve patterns by tag.

## Steps

1. Join a private frame to an utterance
   - packages: internal/record, internal/timeline, internal/session
   - tests: Use a synthetic visual marker with known time and no events. Check the selected frame, offset and missing-video behaviour.
   - needs: none
2. Validate preference observations
   - packages: internal/analyze, internal/review
   - tests: Require app, pattern, sentiment, reason, applicability and frame reference. Check a rejected proposed observation remains distinguishable.
   - needs: 1
3. Retrieve patterns by tag
   - packages: internal/report, internal/webui
   - tests: Exercise two private sessions with a shared tag. Open the right frame and quote without reading source code or publishing a clip.
   - needs: 2
