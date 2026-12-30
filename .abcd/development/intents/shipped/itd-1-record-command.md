---
id: itd-1
impact: additive
shipped_in: v0.2.0
slug: record-command
spec_id: spc-1
severity: major
kind: standalone
---

# One Command Starts the Whole Session

## Press Release

> **Testimony ships `testimony record` — a managed capture launcher that starts a think-aloud session in one command.** It launches the microphone recorder (and, with `-video`, the screen recorder too), writes the session `manifest.json` (app under test, build hash, participant pseudonym, task list), and stamps the shared `t0` wall-clock anchor that every downstream stream aligns to. The QuickTime hand-off — start the recorder by hand, note the time, hope the clocks agree — is gone; a session directory arrives ready for `transcribe`, `merge`, and `report`.
>
> "Before, every session began with a checklist of things I could get wrong — which recorder, which folder, what time it actually started," said Alice, usability researcher. "Now I type one command, talk through the tasks, and stop. The manifest and the t0 anchor are just there."

## Why This Matters

The rest of the pipeline stands or falls on synchronisation: an utterance can only be joined to a click if both sit on one wall clock. Manual capture makes `t0` a human's job, and a mis-noted start time silently corrupts every downstream join. A managed launcher makes the anchor a recorded fact rather than a recollection, and turns session setup from a ritual into a command — which is what makes running many small sessions cheap enough to be routine.

## What's In Scope

- `testimony record` launcher: starts audio capture (and, with `-video`, screen capture too), creates the session directory, writes `manifest.json` with `t0` (epoch ms), app under test, build/commit hash, participant pseudonym, and task list. Participant consent is out of scope here (itd-5).
- The spoken-marker fallback convention ("session start") documented and prompted for, as the belt-and-braces anchor if a stream loses its absolute clock.
- Clean session stop that finalises the manifest and leaves artefacts named as the session layout expects (`audio.wav`, and `screen.mp4` with `-video`, event stream files).

## What's Out of Scope

- Transcription, merging, analysis, or reporting — those verbs already exist or are separate intents.
- In-app interaction instrumentation (rrweb snippets, asciinema wrappers) beyond invoking recorders that are present.
- Any GUI layer; this is the CLI capture surface.
- Third-party app capture specifics (itd-4) and participant consent tooling (itd-5).
- Screen capture as part of the default run: audio-only is the shipped default, with screen capture deferred behind the opt-in `-video` flag (spc-1 §"Default: audio-only, `-video` opts in").

## Acceptance Criteria

- **Given** a configured machine, **when** Alice runs `testimony record` with an app and task list, **then** a session directory exists containing a `manifest.json` with a populated `t0_epoch_ms`, and audio capture is running (screen capture with `-video`).
- **Given** a running session, **when** Alice stops it, **then** the recorders terminate cleanly and the session directory contains the capture artefacts under their expected names.
- **Given** a completed session, **when** `testimony transcribe` and `testimony merge` run over it, **then** they consume the manifest's `t0` without any manual clock entry.

## Audit Notes

<!-- abcd-review: INGESTED receipt=rcp-7ea836bcd161 -->
Fidelity review — receipt rcp-7ea836bcd161 (verifier intent-auditor gpt-6).

Provenance: intent-auditor@gpt-6 · rubric_hash sha256:b81f033fe3ed82e2df7be84d53db417ca891ebc280b11f85a53501dfdc4007c2 · prompt_hash sha256:d8a3fe439c6d2c80d2dee7eb00880b9212cd0a7c29673adac581c8a99a156b42
Input attestations: diff:b599aa3..4fcd0ce@sha256:ea822792e39fb489bda2d2241720a9cd67032c9ae741eab7cbb9f9e1e5757c89; snapshot:d48237e with local changes, cited files concatenated in sorted path order@sha256:a68499c897f1988e64dad3a3e3097a60abac8c9e629acd21c7845d019aa459d7;

Acceptance rollup: MET 1 · MET_WITH_CONCERNS 2 · NOT_MET 0 · INCONCLUSIVE 0

Per-criterion verdicts:
- ac-1 — MET: On a configured Mac, record passes the session details to the manifest writer and launches a microphone process plus the screen process when requested. The manifest test checks the epoch in milliseconds. This review traces the code and fixtures without exercising physical devices.
  evidence: internal/cli/cli.go:252 — "record.Run(record.Options{"
  evidence: internal/cli/cli.go:257 — "Tasks: tasks,"
  evidence: internal/record/record.go:188 — "session.Create(opts.Out, time.Now(), session.Manifest{"
  evidence: internal/session/session.go:116 — "m.T0EpochMS = now.UnixMilli()"
  evidence: internal/session/session.go:117 — "SaveManifest(dir, m)"
  evidence: internal/record/platform.go:22 — "recorders = []string{streamMicrophone}"
  evidence: internal/record/platform.go:24 — "recorders = append(recorders, streamScreen)"
  evidence: internal/record/record.go:554 — "if err := p.Start(); err != nil {"
  evidence: internal/session/session_test.go:47 — "if m.T0EpochMS != now.UnixMilli() {"
- ac-2 — MET_WITH_CONCERNS: An interrupt starts a bounded shutdown for each recorder. The command checks both expected filenames and reports missing, empty or forcibly stopped outputs. A normal stop accepts a non-empty file without decoding it, so this check alone cannot establish that the media plays.
  evidence: internal/record/record.go:78 — "os.Interrupt, syscall.SIGTERM, syscall.SIGHUP"
  evidence: internal/record/record.go:385 — "stopAll(children)"
  evidence: internal/record/record.go:625 — "stopChild(c, stopGrace)"
  evidence: internal/record/proc.go:138 — "c.p.Signal(syscall.SIGINT)"
  evidence: internal/record/proc.go:149 — "c.p.Signal(syscall.SIGKILL)"
  evidence: internal/record/record.go:462 — "hasData := err == nil && fi.Size() > 0"
  evidence: internal/record/record.go:463 — "if c.killed {"
  evidence: internal/record/record.go:476 — "if hasData {"
  evidence: internal/session/session.go:53 — "= "audio.wav""
  evidence: internal/session/session.go:55 — "= "screen.mp4""
  evidence: internal/record/record_test.go:1821 — "func TestStopAllSignalsBothRecordersBeforeWaiting("
- ac-3 — MET_WITH_CONCERNS: The managed WAV needs no manual offset. Transcription treats its start as zero and merge subtracts the manifest epoch from each event. The clock starts before the recorder process, so any delay before its first sample remains unmeasured.
  evidence: internal/record/record.go:178 — "prepareDevices(opts.Out, recorders)"
  evidence: internal/record/record.go:188 — "session.Create(opts.Out, time.Now()"
  evidence: internal/record/record.go:224 — "children, err = start(dir, recorders, opts.Log)"
  evidence: internal/transcribe/transcribe.go:80 — "session.LoadManifest(opts.SessionDir)"
  evidence: internal/transcribe/transcribe.go:385 — "default 0: session audio.wav captured at t0"
  evidence: internal/timeline/timeline.go:617 — "t0, err = man.T0()"
  evidence: internal/timeline/timeline.go:628 — "BuildEntries(t0, utts, ints)"
  evidence: internal/timeline/timeline.go:172 — "float64(rec.T-t0EpochMS) / 1000.0"
  evidence: internal/transcribe/transcribe_test.go:523 — "func TestResolveOffsetInPlace("

Gap audit:
- honoured:
  - One session holds the application, build, participant and tasks. The optional demo writes into that same directory.
    evidence: internal/record/record.go:189 — "App: app,"
    evidence: internal/record/record.go:190 — "Commit: opts.Commit,"
    evidence: internal/record/record.go:191 — "Participant: participant,"
    evidence: internal/record/record.go:192 — "Tasks: tasks,"
    evidence: internal/record/record.go:255 — "serveDemoFn(ln, opts.Addr, dir)"
  - The operator gets a spoken synchronisation prompt and commands for transcription, merging and reporting.
    evidence: internal/record/record.go:647 — "Say “session start” aloud"
    evidence: docs/tutorials/getting-started.md:68 — "Say “session start”"
    evidence: internal/record/record.go:676 — "prefix+"transcribe -session "+dir"
    evidence: internal/record/record.go:691 — "prefix+"merge -session "+dir"
    evidence: internal/record/record.go:692 — "prefix+"report -session "+dir"
- diverged:
  - Automatic capture is specific to macOS. On other platforms the command creates the session and directs the operator to an external recorder.
    evidence: internal/record/platform.go:15 — "if goos != "darwin" {"
    evidence: internal/record/platform.go:19 — "use an external recorder for voice and transcribe with -audio"
    evidence: internal/record/record.go:282 — "if !running {"
  - The common clock uses the session creation time as an approximation of the first audio sample.
    evidence: internal/session/session.go:116 — "m.T0EpochMS = now.UnixMilli()"
    evidence: internal/record/record.go:224 — "children, err = start(dir, recorders, opts.Log)"
    evidence: internal/transcribe/transcribe.go:385 — "default 0: session audio.wav captured at t0"
- missing: (none)
<!-- abcd-review-end receipt=rcp-7ea836bcd161 -->
