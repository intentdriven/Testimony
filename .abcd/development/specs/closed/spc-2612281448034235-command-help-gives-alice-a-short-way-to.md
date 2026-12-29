---
id: spc-2612281448034235
slug: command-help-gives-alice-a-short-way-to
intent: itd-2612281445272390
origin: researcher-authored
production_mode: hand-written
---
# Find the right command and recover from a failed run

## Summary

Retrospective plan for the local changes based on `d48237e`. The acceptance criteria belong to [itd-2612281445272390](../../intents/shipped/itd-2612281445272390-command-help-gives-alice-a-short-way-to.md).

## Stop conditions

Stop on an implicit write during help, a command that chooses a different executable or a false success on delivery failure.

## Design

### Describe one command and its next action

Dispatch a help topic through the flag set for its command before resolving session paths. Reject a flag in place of a required value except where the literal is explicit. Centralise copying of shell arguments, including runs from source. Distinguish usage errors, runtime failures and a failed confirmation after a successful write.

## Footprint

- packages: internal/cli, cmd/testimony, internal/session
- tests: Route help through the real command parser, Preserve paths and report partial success.

## Steps

1. Route help through the real command parser
   - packages: internal/cli, cmd/testimony
   - tests: Exercise command help, version shortcuts, missing values, exit status and read-only help.
   - needs: none
2. Preserve paths and report partial success
   - packages: internal/cli, internal/session, cmd/testimony
   - tests: Execute shell suggestions from different directories and close a real output pipe before a save.
   - needs: 1
