---
id: spc-2612281448053288
slug: reviewers-can-replace-an-unchecked
intent: itd-2612281445295177
origin: researcher-authored
production_mode: hand-written
---
# Keep human decisions intact through retries and corrections

## Summary

Retrospective plan for the local changes based on `d48237e`. The acceptance criteria belong to [itd-2612281445295177](../../intents/shipped/itd-2612281445295177-reviewers-can-replace-an-unchecked.md).

## Stop conditions

Stop if a reader can see half an answer, a stale verdict saves or an operator is told to repeat a saved decision.

## Design

### Serialise only a deliberate decision

Check the entire response, including nested objects, before committing any rows. Publish a staged file only after verifying the current record stream under lock. Re-read a replaced target after waiting. Compare both ends of duplicate decisions. Keep prompts, EOF, explicit decisions and saved confirmations separate.

## Footprint

- packages: internal/session, internal/analyze, internal/drafttests, internal/coderefs, internal/review, internal/cli
- tests: Validate proposed answers and escapes from a failed edit, Publish complete snapshots and append against current evidence, Distinguish a failed question from a failed confirmation.

## Steps

1. Validate proposed answers and escapes from a failed edit
   - packages: internal/session, internal/analyze, internal/drafttests, internal/coderefs
   - tests: Check repeated keys, nulls, extra objects, rubric declarations and exactly sized final lines.
   - needs: none
2. Publish complete snapshots and append against current evidence
   - packages: internal/session, internal/review, internal/drafttests, internal/coderefs
   - tests: Compete writers, hold a reader open, change each duplicate target and fail a write.
   - needs: 1
3. Distinguish a failed question from a failed confirmation
   - packages: internal/cli, internal/session, internal/review
   - tests: Interrupt input and output on either side of the append and try reserved export paths.
   - needs: 2
