---
id: spc-2612281448036625
slug: alice-records-microphone-audio-or-tries
intent: itd-2612281445280911
origin: researcher-authored
production_mode: hand-written
---
# Finish a recording with the right clock and complete events

## Summary

Retrospective plan for the local changes based on `d48237e`. The acceptance criteria belong to [itd-2612281445280911](../../intents/shipped/itd-2612281445280911-alice-records-microphone-audio-or-tries.md).

## Stop conditions

Stop before touching live devices or participant media, or if a pending response can keep the session locked.

## Design

### Coordinate capture around the session clock

Complete device discovery before creating the manifest. Start the requested recorders, run the optional demonstration against the same directory and hold a session lock until shutdown. Signal all children before waiting. Close both event streams behind the append lock and send responses outside it.

## Footprint

- packages: internal/record, internal/session, internal/demo, internal/cli
- tests: Set the clock after setup and stop the recorders together, Capture a click without speech tools.

## Steps

1. Set the clock after setup and stop the recorders together
   - packages: internal/record, internal/session
   - tests: Use simulated devices and a delayed probe. Confirm dispatch order and recovery after a status failure.
   - needs: none
2. Capture a click without speech tools
   - packages: internal/demo, internal/cli
   - tests: Post synthetic interactions while serving the demo, stop with a stalled client and verify the printed follow-up.
   - needs: 1
