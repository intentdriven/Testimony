---
id: adr-2612291434316376
slug: use-a-local-recording-for-visual-replay
status: accepted
accepted_by: "the person"
accepted_at: 2026-12-29T14:34:47Z
date: 2026-12-29
supersedes: null
superseded_by: null
related_intents: [itd-2612291347570955, itd-2612291348207288]
related_rfcs: []
related_adrs: []
---

# ADR-2612291434316376: Use a local recording for visual replay

## Context

A reviewer needs to see a tab or window when the participant speaks. An
HTML mock may change after the session. Terminal applications depend on
an environment that a reviewer may not have. Repeating an action can also
write data or submit a request twice.

## Decision

The maintainer chooses optional local video. The
[local browser interface](0002-local-browser-interface.md) asks the
operator to select one tab or window for each recording. Testimony starts
the session when the microphone clock advances. The chosen surface and
the microphone are recorded separately. Replay seeks within local media
and aligns the microphone on the signed session clock.

The [action view](../../intents/shipped/itd-2612291347570955-alice-selects-a-sentence-sees-nearby.md)
takes its times and labels from evidence on that clock. It uses the report
window to find nearby events and the exact row to select a tied timestamp.

## Alternatives Considered

- Video preserves the visible result across applications and custom
  renderers. Its storage cost and privacy implications require consent
  and explicit export choices.
- A saved page with replayed input is smaller for some mocks. It depends
  on the original scripts and environment and can repeat side effects.
- A log of actions is searchable and compact. It remains useful on
  its own but cannot show what appeared on screen.

## Consequences

- An operator can review an interaction without opening the application.
  A click label still needs an instrumented page or a separate event log.
- WebM recordings from a live encoder may lack duration and a seek
  index. Testimony adds these for supported layouts when recording.
  Existing evidence and imported media stay byte-for-byte intact.
- Video support depends on the browser. Microphone capture, transcription
  and text review work without permission to share a window.
- A Markdown report links to the recordings. A complete archive carries
  the recordings and raw captures. The operator sees the inventory and
  a warning before requesting the archive.
