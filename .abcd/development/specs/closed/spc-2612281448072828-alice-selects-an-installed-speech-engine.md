---
id: spc-2612281448072828
slug: alice-selects-an-installed-speech-engine
intent: itd-2612281446379226
origin: researcher-authored
production_mode: hand-written
---
# Transcribe on the same computer and cancel without losing audio

## Summary

Retrospective plan for the local changes based on `d48237e`. The acceptance criteria belong to [itd-2612281446379226](../../intents/planned/itd-2612281446379226-alice-selects-an-installed-speech-engine.md).

## Stop conditions

Stop on an implicit download, remote processing, missing earlier evidence or a claim of recognition accuracy based on synthetic repetition.

## Design

### Recognise speech from an existing recording

Resolve installed whisper.cpp tools, model and language locally. Keep playback independent of their availability. Allow one live job and expose a cancellation path. On success merge speech against the existing events. Compare CLI and browser results on the same recording.

## Footprint

- packages: internal/webui, internal/transcribe, internal/timeline
- tests: Explain readiness and serialise local recognition, Merge successful local speech and verify playback.

## Steps

1. Explain readiness and serialise local recognition
   - packages: internal/webui, internal/transcribe
   - tests: Check missing and empty model files, the selected model and language, a busy job and a cancelled process.
   - needs: none
2. Merge successful local speech and verify playback
   - packages: internal/webui, internal/timeline
   - tests: Exercise a stub and a real local model on synthetic speech, checking event retention, cancellation and CLI report equality.
   - needs: 1
