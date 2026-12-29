---
id: itd-2612281446379226
slug: alice-selects-an-installed-speech-engine
spec_id: spc-2612281448072828
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2612281446377500, itd-2612281445293471]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
related_issues: [iss-2612281457577104, iss-2612281457576136, iss-2612281513055215]
---

# Transcribe on the same computer and cancel without losing audio

## Press Release

> Alice selects an installed speech engine and model, transcribes a recording locally and checks the result against playback. “If I cancel a long job, the recording is still there,” says Alice.

## Why This Matters

A reviewer needs a way to move from audio to searchable speech without uploading a recording, plus a useful path when no model is installed.

## Mechanism

The browser asks the local command to run a single cancellable recogniser and reuse session publication and merge. A stopped job with an earlier timeline tests whether any evidence is lost.

## Scope Conditions

- Browser recognition requires an installed whisper.cpp executable and compatible model on the same computer. Accuracy is checked by a human. The CLI retains its additional engine choices. <!-- cond: cond-2612281448074818 -->

## Acceptance Criteria

- **Given** no recogniser or model, **when** Alice opens saved audio, **then** playback and saving work and the interface explains the missing setup.
- **Given** an installed model and a recording with interactions, **when** Alice chooses transcription, **then** the resulting local transcript and timeline keep the interactions on the existing clock.
- **Given** a running job and earlier evidence, **when** Alice cancels or the recogniser fails, **then** the audio and earlier timeline stay available for another attempt.

## Planning basis

This is a retrospective plan for the local work based on `d48237e`. Its criteria describe observable outcomes. The comparison records the evidence and its limits separately.

## Decisions

Keep this intent separate from itd-2612281446377500. A recording works without recognition. Transcription adds an optional local engine and cancellation.

## Audit Notes

The [recognition specification](../../specs/closed/spc-2612281448072828-alice-selects-an-installed-speech-engine.md) covers the local feature. The [timing follow-up](../../specs/open/spc-2612281541275722-local-speech-timing.md) keeps the unexplained observation open. The [comparison](../../research/2026-12-28-intent-comparison.md) records the evidence for each criterion.

## Grounds

- pursued: Local recognition should add speech without sacrificing a recording or its events. Cancellation that changes either file or success that drops a click would disprove this.
