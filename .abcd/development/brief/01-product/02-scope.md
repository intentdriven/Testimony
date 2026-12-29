# Scope

## In scope, by phase

The phased plan (status detail in
[`../06-delivery/01-phases.md`](../06-delivery/01-phases.md)):

1. **Phase 0 — manual pilot.** One self-session, tooling run by hand, to
   validate sync quality and the join window. Done.
2. **Phase 1 — the CLI.** `record` (launcher + manifest + t0), `transcribe`
   (wraps a local Whisper engine), `merge`, `report`; single static binary.
3. **Phase 2 — analysis layer.** Rubric, finding schema, chunking, report
   generation with findings; the human verification pass.
4. **Phase 3 — codebase mapping.** Mapping confirmed findings by selector
   or route, reviewing source references and drafting issues.
5. **Phase 4 — Mode B.** Keyframe extraction + multimodal identification;
   the pattern-library format; optional rrweb browser extension.
6. **Phase 5 — participant-ready.** Consent templates, pseudonymisation,
   retention automation; moderated-session support (diarisation on).

## Current status

On macOS and Linux, `sample` creates a narrated offline session, `ui`
opens a local browser library and `status` shows the next action in the
terminal. The browser supports microphone recording and optional tab or
window recording with consent. Managed capture through `record` requires
macOS. The instrumented `demo` captures interactions and `import` reads
terminal output from a recording.

Reviewers can jump from a sentence to its nearby actions and replay
recorded footage. With missing or undecodable sound, Play advances a
silent timeline and Watch screen remains available for valid video.
The browser offers a linked Markdown report or a ZIP of the recognised
session files, including private raw evidence.

`transcribe` runs locally. `merge` aligns speech and events for `report`.
`analyze` emits the whole timeline as one request for a host to answer,
then validates the answer into `findings.jsonl`. `review` appends human
verdicts. Confirmed Mode A findings support regression test drafts through
`draft-tests`. Those with a selector or route also support
[`map`](04-analysis.md#codebase-mapping) and issue drafts.

## Out of scope (for now)

- Performance or timing measurement of users (think-aloud alters timing;
  see [`../02-constraints/04-ethics.md`](../02-constraints/04-ethics.md)).
- Cloud ASR of any kind — transcription is local by design.
- Standalone native macOS and iOS clients.
- Mapping terminal command or output text to source locations.
- Quantitative claims from sessions: findings are qualitative signals, not
  statistics.
