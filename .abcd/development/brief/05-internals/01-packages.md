# Package map

`cmd/testimony/main.go` calls `cli.Run` and exits with its return code.
The implementation lives under `internal/` and the embedded sample under
`examples/`.

- **`internal/cli`** — parses flags, shows terminal summaries and dispatches
  `sample`, `ui`, `status`, `record`, `demo`, `transcribe`, `import`, `merge`,
  `report`, `analyze`, `draft-tests`, `map`, `review`, `version` and `help`.
  Command help uses the command's own `flag.FlagSet`. The release process
  stamps `Version`. Exit codes distinguish failure (1) from usage errors (2).
- **`internal/sample`** — stages the six example inputs plus synthetic
  narration and a seekable screen recording. Both `sample` and `ui`
  publish the session after the standard merge and report steps.
- **`internal/webui`** — serves the embedded browser interface and session
  library on the local computer. It supports recording, import, guided
  local transcription setup, evidence review, replay and export of a
  report or a complete session.
- **`internal/demo`** — the instrumented demo app: an embedded single-page
  settings prototype (`assets/index.html`, via `go:embed`) plus an HTTP
  server that creates the session directory and appends the two capture
  streams (`interactions.jsonl`, `events.rrweb.jsonl`) line by line.
- **`internal/record`** — the managed capture launcher: creates the session
  directory (via `session.Create`, the same code path `demo` uses), starts
  the microphone recorder — and, with `-video`, the screen recorder — as
  ffmpeg subprocesses on macOS, and stops them cleanly on Ctrl+C.
- **`internal/tail`** — retains the last 8 KiB of subprocess output for
  recording and transcription diagnostics.
- **`internal/session`** — the on-disk layout of a session: the `Manifest`
  schema, well-known file-name constants, the shared size caps
  (`MaxJSONLLine`/`MaxJSONLBytes`/`MaxAnswerBytes`), and generic JSONL read/write
  helpers (`ReadJSONL[T]`/`WriteJSONL[T]`). The three review files
  (`findings.jsonl`, `tests.jsonl` and `refs.jsonl`) share two writers.
  `AppendRecord` checks size limits, verifies the target under lock when
  requested and rolls back a partial write. `CommitRecords` checks for human
  decisions under lock and stages the replacement before committing it
  ([ADR 0001](../../decisions/adrs/0001-one-append-primitive-and-one-review-verb.md)).
- **`internal/timeline`** defines `Utterance`, `Word`, `Interaction` and
  `Entry`. `Merge` and `ScanForStatus` share a chronological reader that
  indexes only out-of-order inputs. Speech comes first on ties and event
  IDs keep their source positions. `EventsNear` selects the join window.
- **`internal/transcribe`** — the local ASR pipeline: engine detection
  (WhisperX preferred, whisper.cpp fallback), ffmpeg audio conversion,
  ffprobe offset derivation, per-engine subprocess runners that parse the
  engines' JSON output files into engine-neutral segments, and the mapping of
  segments to the `Utterance` schema. Fixture-tested against golden JSONL
  files in `testdata/`.
- **`internal/cast`** — the terminal import path: a streaming asciicast reader
  that resolves v2's absolute times and v3's interval sums into one absolute
  recording clock, the offset resolution from the cast header's own timestamp,
  the coalescer that turns adjacent output events into one record per displayed
  line, and the all-or-nothing rewrite of `interactions.jsonl` that replaces
  only the records this importer wrote. Named for the artefact it parses because
  `import` is a Go keyword. Fixture-tested against a v2/v3 pair describing one
  recording, plus a golden JSONL file, in `testdata/`.
- **`internal/report`** — Markdown rendering of a merged timeline: the
  event↔utterance attachment pass (the same window test as
  `timeline.EventsNear`, inlined and keyed by position so the join does not
  depend on id uniqueness), standalone-event interleaving, and the rendered
  Findings section.
- **`internal/analyze`** — the first-pass analysis layer: emits a
  self-contained, host-delegated analysis request (a versioned rubric plus
  the session's timeline) and is the sole validation boundary for the
  model's answer, writing validated findings to `findings.jsonl`.
- **`internal/drafttests`** — the regression-test drafting layer: emits a
  self-contained, host-delegated drafting request (a versioned rubric plus each
  confirmed Mode A finding and its event window, via `Windows`), is the sole validation
  boundary for the model's answer (writing proposed drafts to `tests.jsonl`),
  records the human accept / edit / reject decision as an appended record, and
  renders the accepted and edited drafts as a Markdown test plan. It shares
  `analyze.ConfirmedFindings` with `internal/coderefs`.
- **`internal/coderefs`** — emits mapping requests for confirmed Mode A
  findings with a selector or route. It checks proposed paths and optional
  line numbers, stores references and decisions in `refs.jsonl` and renders
  Markdown issue drafts.
- **`internal/review`** — records human verdicts on candidate findings, each
  appended to `findings.jsonl` as a separate, non-destructive record rather
  than an in-place rewrite, so a finding's birth state and full verdict
  history both survive. It delegates `-kind tests` to `internal/drafttests`
  and `-kind refs` to `internal/coderefs`.
