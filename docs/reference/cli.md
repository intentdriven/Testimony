# Command-line reference

Use `testimony --help` for the commands in your [installation](../how-to/install.md).
This reference covers builds that list `open`, `sample`, and `record clicks`.

**On v0.4.0, use `testimony demo` for clicks only.** That release treats
`testimony record clicks` as a request to record the microphone, even
with `--help`.

```
testimony --help
testimony <verb> [noun] --help
testimony <verb> [noun] [flags]
testimony --version
```

The verb names the action. When the command takes a noun, it comes
immediately after the verb, before the flags. For example,
`testimony review tests --help` lists just the options for reviewing
test drafts. Square brackets mark optional parts of the command.

With standard input and output connected to a terminal, `testimony` alone
shows the current session's [status](#testimony-status). Outside a session
it offers the offline sample, browser, and command help. When the home
directory is missing or relative, the `sample` and `open` suggestions
include `-out ./sessions`. Neither view starts a recording or creates
files. A malformed manifest reports an error.

If either stream is redirected, a bare invocation prints usage on standard error and exits with status 2. An unknown command also exits with status 2.

A recognised flag cannot stand in for a missing value. For a literal filename that matches another flag, use the equals form, such as `-out=-render`. A single `-` still selects standard input where supported. Negative offsets and windows work with either a space or an equals sign.

## Exit status

| Status | Meaning |
|---|---|
| 0 | success |
| 1 | runtime error — the message is printed to stderr as `testimony: <error>` |
| 2 | usage error — a bare invocation with redirected input or output, an unknown command, an unexpected positional argument, an unparseable or invalid flag value, a missing required flag, or a flag combination that is not allowed |

## Session files and output

A live `record clicks` or `record` session holds a lock until capture stops.
`transcribe`, `import`, `merge`, and `report` use the same lock. An ingest
takes the lock when saving findings, test drafts, or code references.
An overlapping command that cannot acquire the lock exits with status 1
and reports that the session is busy. A report also holds the findings
steady while it reads the verdicts. Downloads release these locks before
sending the document.

Testimony leaves the session available while it reads an answer. Before
saving, it checks that the source still matches the one used to validate
the answer. For findings this is the timeline. For test drafts and code
references it is the findings and their verdicts. A change stops the
import and leaves the existing file intact. Check the answer against the
current evidence before trying again.

Model requests, rendered test plans, and issue drafts have a 64 MiB limit.
Testimony stops at the limit without writing partial output or replacing
an existing file. For requests from `draft tests` or `map code`, reduce
`-window`. For rendered documents, check repeated evidence and long fields
in the source files.

An ingest accepts a bare array or a single JSON object with one records array. Each answer can contain up to 1,000 records, the number of distinct three-digit IDs. An optional `rubric` names a known version. Empty or null rubrics, repeated rubric or array keys and repeated fields within a record are errors. Field names that differ only in case count as the same name. A replacement checks for human decisions under the file lock and writes the answer to a temporary file before publishing it. A failed write leaves the previous file intact.

For `analyze`, `draft tests` and `map code`, `-out FILE` cannot name a [session file](session-directory.md) in that session's root, even if the file is absent. A mapping request also has to stay outside the session directory because it includes the repository path. An invalid destination is a usage error. A failed document write to stdout or a file is a runtime error. If the file is saved but the confirmation cannot reach stdout, Testimony repeats the confirmation on stderr and exits with status 1.

## Session directory inference

The commands `status`, `transcribe`, `import`, `merge`, `report`, `analyze`,
`draft tests`, `map code` and `review` use `-session DIR` to select an
existing session. An explicit directory takes precedence.

Without `-session`, these commands use the current directory if it
contains a Testimony session manifest. This works like `-session .`,
with one extra message on standard error. For example, `merge` prints
`merge: using session . (inferred from the current directory)`. Standard
output remains available for the command's result.

[`manifest.json`](session-directory.md#manifestjson) must be a regular
file. A directory or symbolic link with that name does not count.
A readable JSON manifest with a missing or empty `session` field gives
the following error for `report`.

```
report: -session is required (the current directory holds a manifest.json, but it is not a session manifest: no "session" field)
```

If the inferred `manifest.json` fails to parse, the command prints the inference notice, reports the parse error and exits with status 1 before writing any files.

Testimony searches only the current directory. An explicitly empty
`-session` is a usage error. With neither `-session` nor a local manifest,
the command exits with status 2. For example, `report` prints

```
report: -session is required (no -session flag, and the current directory holds no regular manifest.json file)
```

Resolution is the last of a command's invocation checks, so a run refused for any other flag reports only that flag and announces no session.

`record`, `record clicks` and `sample` create new sessions. These commands and `open` use `-out` to select the [parent directory](#where-a-new-session-lands).

## Where a new session lands

`record`, `record clicks` and `sample` create a session under the `-out` root.
`open` uses the same root for the browser library. The default is
`~/Testimony/sessions`, resolved against the home directory at the time of
the run. Testimony creates the root and any missing parents on demand.

`-out DIR` selects a relative or absolute path for one invocation.
For example, `-out sessions` uses the `sessions/` folder inside the
current directory. There is no separate configuration file or
environment variable for the session root.

If the home directory is missing or relative, omitting `-out` gives
exit status 2. For example, with `HOME` unset, `record` reports

```
record: -out is required (the default root ~/Testimony/sessions cannot be resolved: $HOME is not defined); pass -out DIR
```

`record` and `record clicks` print the session directory on start-up. `sample` prints commands containing the new directory once the report is ready.

## `testimony sample`

```
testimony sample [-out ~/Testimony/sessions]
```

Creates a new `sample-` directory with a unique suffix under the selected
root. The command copies a synthetic transcript, interactions, findings,
test drafts and references with a matching manifest. It includes 82 seconds
of synthetic narration (`audio.wav`) and a matching screen recording
(`screen.webm`). It runs the same merge and report generation as
`testimony merge` and `testimony report` with the default window.
Each invocation leaves existing directories untouched.

The command prints the speech and event counts and commands to open the
library, read `report.md` and render the accepted test cases. If the parent
path contains a character the terminal cannot display, the instructions
name the new folder and give commands to run inside it. The installed
executable contains all the inputs. No checkout, network, recording
permission or transcription tools are required.

## `testimony status`

```
testimony status [-session DIR] [-no-color]
```

Shows the session name, app and participant when present, the number of pending
items in each queue and one command to run. The session name must contain
visible text. The counts use the latest human
decision on each record. The first non-empty queue determines the suggestion.

| Pending items | Suggested action |
|---|---|
| Unverified findings | `review -guided` |
| Proposed test drafts | `review tests -guided` |
| Proposed code references | `review refs -guided` |

With no pending reviews, a non-empty timeline usually leads to `report`.
When `transcript.jsonl` or `interactions.jsonl` is newer than the timeline,
`status` compares its records with the saved entries. A newer manifest also
triggers the interaction check because `t0_epoch_ms` sets the start of the
session clock. Empty streams do not trigger a merge suggestion.

A difference in the transcript, interactions or their timing leads to
`merge`. An identical re-import or a change to the app name alone leads to
`report`. If a file copy preserves an older modification time, run `merge`
explicitly to include any changes.

`status` never rebuilds the timeline. Running `merge` replaces it from the
available inputs. Keep a copy of any independent edits before merging.

Without a non-empty timeline, audio awaiting a transcript leads to
`transcribe`, and transcript or interaction records lead to `merge`.
An empty session points to transcription help. If permissions block
writing the transcript, timeline, or report, `status` asks you to check
write access to the file and its folder. It creates no files. A busy
session or a read error exits with status 1.

In a terminal, the start screen and `testimony open` show a three-line
logo. `testimony --help` and `testimony status` use a one-line version.
The summary writes to standard output. Redirected output omits the logo
and colour. The `-no-color` flag suppresses colour for `status`. A
non-empty `NO_COLOR` or a missing, empty or `dumb` value of `TERM`
disables colour for all four views. A non-UTF-8 locale uses an ASCII logo and a slash
between the app and participant.

## `testimony open`

```
testimony open [-out ~/Testimony/sessions] [-no-open]
               [-model large-v3-turbo] [-language en]
```

Serves the [local interface](../how-to/use-the-local-interface.md) on a
loopback port chosen at launch. Prints a private link and library directory to
standard output. The link grants library access until the server stops.
The default browser opens with a separate single-use link that expires
after two minutes. Closing the browser leaves the server running.

An interactive terminal shows the logo, address, library, and stop key.
A non-empty `NO_COLOR` or a dumb terminal disables colour.
Redirected output contains the full private link on the first line.

| Flag | Meaning |
|---|---|
| `-out DIR` | Library root. Each visible, direct subdirectory with a readable session manifest is a separate session. Directory symlinks are excluded. |
| `-no-open` | Prints the URL without starting a browser. |
| `-model NAME` | Installed whisper.cpp model name or path to a ggml file. The default is `large-v3-turbo`. |
| `-language CODE` | Spoken language for local recognition. The default is `en`. |

The browser records up to two hours of audio or imports a compatible file
of up to 256 MiB and two hours. It converts audio to 16 kHz mono PCM.
Video is optional. A supported browser records one chosen tab or window
without system audio. The video limit is 512 MiB. A video import requires
the accompanying microphone recording.

Transcript and interaction files each have a 16 MiB limit. Importing a log
requires its original session start time in epoch milliseconds. A log added
during a recording uses the recording's start time.

Only transcription requires `whisper-cli` and a local model. One transcription
runs at a time per server. The interface preserves existing transcripts
and findings. It replaces a timeline during transcription only when the
timeline matches the merge of the saved interaction log alone.
**Speech setup** checks the engine and model files. Selecting **Use Tiny
English** uses `~/models/ggml-tiny.en.bin` for English speech in that tab.
The launch settings stay in effect for other tabs.

The default `report` window of 2.5 seconds on either side of a sentence
also determines its nearby actions and replay interval. **Export** offers
a Markdown report or a [complete session ZIP](session-directory.md#session-exports)
as soon as a recording is saved. Without a timeline, the browser report
includes session details and recording links. The `report` command
requires a timeline.
**Analysis request** downloads a separate text request. Imported findings
have an unrecorded backend and no model name. Decisions append to
`findings.jsonl`.

## `testimony record clicks`

First check that `testimony --help` lists `record clicks`. **On v0.4.0,
use `testimony demo` for clicks only.** That release can start the
microphone even with `testimony record clicks --help`.

`testimony record clicks` serves the demo app and captures browser
interactions without using the microphone. To capture voice as well,
use a separate recorder or [`testimony record -demo`](#testimony-record)
on macOS.

```
testimony record clicks [-addr :8737] [-out ~/Testimony/sessions]
```

| Flag | Default | Meaning |
|---|---|---|
| `-addr` | `:8737` | listen address (a bare `:port` binds loopback `127.0.0.1` only) |
| `-out` | `~/Testimony/sessions` | root directory for new session folders, created on demand (see [where a new session lands](#where-a-new-session-lands)) |

Behaviour: creates a new session directory named after the current time (`YYYY-MM-DD_HHMMSS`) under the `-out` root, writes `manifest.json` (app `testimony demo`, participant `P1`, one seeded default task, `t0_epoch_ms` set to now), serves the demo page at `/`, and appends captured events via two endpoints:

- `POST /api/interactions` — one JSON object per request, appended as one line of `interactions.jsonl`.
- `POST /api/events` — a JSON array per request, each element appended as one line of `events.rrweb.jsonl`.

Both accept POST only (405 otherwise) and require a loopback remote peer, a loopback `Host`, and — when an `Origin` header is present — a loopback origin, and `Content-Type: application/json` (403 for any of the first three, 415 for the last). This guards the unauthenticated write endpoints against cross-site and DNS-rebinding forgery, and against a non-browser client on the same network simply forging a loopback `Host`. They return 204 on success and 400 on malformed bodies; `/api/interactions` also refuses with 400 any record `merge` would refuse — a body that is not a JSON object, or one missing the required `t` (a positive epoch-millisecond time on a plausible session clock) or `kind`. `POST /api/interactions` limits the body to 4 MiB — the readable JSONL line limit, since one request becomes one line — and also refuses with 413 a record that fits that limit alone but whose timeline entry would not once `merge` wraps it (a `src`/`id`/`payload` envelope on the session-relative clock, see [`timeline.jsonl`](session-directory.md#timelinejsonl)), one that would push `interactions.jsonl` past the session's 16 MiB total-size limit, or one whose own timeline entry would push the session's merged `timeline.jsonl` past that same limit even while `interactions.jsonl` itself stays under it (see [`session-directory.md`](session-directory.md)); `POST /api/events` limits the batch body to 8 MiB, refusing with 413 a batch over that cap or a batch element that would itself exceed the 4 MiB line limit — `events.rrweb.jsonl` is archival and carries no total-size cap. A body that passes every check but fails to append (a filesystem error) answers 500 rather than a false 204. Both paths are exact: any other `/api/…` path answers 404, and every other path serves the demo page to GET and HEAD, answering 405 (`Allow: GET, HEAD`) to any other method — so a capture post that misses an endpoint by a character is refused rather than answered with the page. Every refused capture write is logged to stderr, the operator's only signal, since the page posts via `sendBeacon`, which surfaces no status. The command blocks until interrupted (`Ctrl+C`).

With an explicit non-loopback `-addr` host (e.g. `0.0.0.0:8737`), other
devices can view the page. The server refuses their capture posts even if
they send a loopback `Host`. Only the computer running `record clicks`
or `record -demo` can write evidence. The command warns about this limit
at start-up.

## `testimony transcribe`

Transcribes a voice recording into `transcript.jsonl` using a local ASR engine.
The engine’s JSON output must be a regular file of at most 64 MiB.
Testimony refuses symbolic links and keeps the existing transcript if the
engine output fails these checks.

```
testimony transcribe [-session DIR] [-audio FILE]
                     [-engine auto|whisperx|whispercpp] [-model large-v3-turbo]
                     [-language en] [-offset SECONDS]
                     [-device auto|cpu|cuda] [-compute_type auto|int8|float16|…]
                     [-vad auto|silero|pyannote]
```

| Flag | Default | Meaning |
|---|---|---|
| `-session` | *(inferred)* | session directory; when omitted, the current directory if it holds a Testimony session `manifest.json` (see [session directory inference](#session-directory-inference)) |
| `-audio` | *(optional)* | voice recording (`.m4a`, `.mov`, or `.wav`) to convert into the session's `audio.wav`. Omit to reuse an `audio.wav` already in the session (as a `testimony record` session has); required only when the session has none |
| `-engine` | `auto` | ASR engine: `auto`, `whisperx`, or `whispercpp`. `auto` prefers `whisperx` on PATH, then `whisper-cli` |
| `-model` | `large-v3-turbo` | Whisper model name, or (whispercpp) a ggml model file path. A whispercpp model name resolves to `ggml-<name>.bin` searched in `~/.cache/whisper.cpp`, `~/.cache/whisper`, `~/.local/share/whisper.cpp`, and `~/models` |
| `-language` | `en` | spoken language code |
| `-device` | `auto` | (whisperx) inference device: `auto`, `cpu`, or `cuda`. `auto` picks `cuda` only when an NVIDIA GPU is present, and never on macOS |
| `-compute_type` | `auto` | (whisperx) compute type: `auto`, `int8`, `float16`, … . `auto` follows the device: `float16` on CUDA, `int8` on CPU |
| `-vad` | `auto` | (whisperx) VAD method: `auto`, `silero`, or `pyannote`. `auto` picks `silero`; `pyannote` fails under newer torch versions |
| `-offset` | derived | audio-to-session clock offset in seconds. When not given: with `-audio` naming a file other than the session's own `audio.wav`, derived from the recording's creation time minus the manifest's `t0_epoch_ms`, or 0 when derivation is impossible; without it (including `-audio audio.wav`), read back from `audio.offset.json` when the session has one, else 0. A non-finite value, or one beyond ±10⁹ seconds (the bound every derived or persisted offset already meets), is a usage error |

The `-model`, `-language` and `-compute_type` flags require non-blank values. The command reads the session manifest. With an external `-audio` file, ffmpeg converts the recording to a temporary 16 kHz mono WAV. The engine reads this file. With no `-audio`, or a path to the session's own `audio.wav`, it reads the session recording in place. The command checks the transcript and its combined timeline size with readable interactions before replacing the session files. A conversion or engine failure leaves the original audio, offset and transcript intact. A failed publication attempts to restore the prior files and reports any restoration error.

While the engine is still running, a status line ("`whisperx: still running (Ns elapsed)`" or the `whisper-cli` equivalent) prints every 5 seconds, since a CPU-only run can otherwise sit silent for minutes with no other output. Always prints the offset it used and its provenance — one of:

- `from -offset flag` — the explicit flag, which always wins;
- `derived: audio creation_time − manifest t0` — derived for an external recording;
- `default 0: audio creation time unavailable` — an external recording whose creation time could not be read, or for which `ffprobe` was not found on PATH;
- `persisted: audio.wav converted from an external recording (+3.20s)` — read back from `audio.offset.json`, the printed value being the persisted offset;
- `default 0: session audio.wav captured at t0` — a session whose `audio.wav` was captured here and has no sidecar.

It then prints `transcribed N utterances → <path>`. With an `-audio` that names a file other than the session's own `audio.wav`, the offset in force is written to `audio.offset.json`; without it (including `-audio audio.wav`), the sidecar is rewritten only when an explicit `-offset` is given and the session already has one. A later bare run reuses the persisted value.

## `testimony import`

Imports an [asciinema](https://asciinema.org) recording into the
session's `interactions.jsonl`. Testimony aligns terminal output with
the session clock and preserves the original file as `terminal.cast`.
The command reads an existing recording locally. It never starts a
terminal recorder.

```
testimony import [-session DIR] [-cast FILE] [-offset SECONDS]
```

| Flag | Default | Meaning |
|---|---|---|
| `-session` | *(inferred)* | session directory; when omitted, the current directory if it holds a Testimony session `manifest.json` (see [session directory inference](#session-directory-inference)) |
| `-cast` | *(optional)* | asciicast file to import. Omit to re-import the session's own `terminal.cast`, which is what makes correcting an offset a one-line command. A `-cast` resolving to that same file is the omitted case, so the archive is never copied onto itself. Unlike `-audio`, no extension is required: the cast's own header decides whether a file is importable |
| `-offset` | derived | cast-to-session clock offset in seconds — the value added to every cast-clock time to place it on the session clock. A non-finite value, or one beyond ±10⁹ seconds, is a usage error |

**What is read.** Both asciicast formats are accepted and told apart by the header's `version` field: **v2** event times are absolute seconds since recording start, **v3** event times are intervals since the previous event, reconstructed by a running sum. Both are reconstructed onto one exact integer clock — microseconds, which is finer than either format writes — so the same recording in either format yields byte-identical records, and the operator never has to state which their recorder wrote. Any other version is refused by name. The header's `version` and `timestamp` are the only fields read; every other one is ignored, since both formats are extensible. A cast is read within two bounds: 16 MiB for a single line and 64 MiB for the whole file.

**Which events are kept.** Only `o` (output) events contribute to
`interactions.jsonl`. The importer skips `i` (input), `r` (resize),
`m` (marker), `x` (exit) and unrecognised events, then prints the
counts by code. **Terminal output can include commands echoed by the
shell.** The original `terminal.cast` also retains any recorded input.

**How output becomes records.** A shell echoes a typed command back roughly one keystroke at a time, so adjacent output accumulates into one record per line the terminal displayed. A record closes at the first of: a **newline** (included in the record); an inter-event **gap of 250 ms** or more, which closes output that never ends in a newline, such as a bare prompt; a **span of 1 second** measured from the record's first event, so a record's stated time is never more than a second stale against `report`'s 2.5-second join window; or the JSONL line budget. A record's `t` is the instant its first rune arrived. Carriage returns are kept and are **not** a boundary, so a progress line redrawing over itself is one record holding its frames rather than one record per frame. The importer drops and counts blank records such as a lone carriage return. It keeps a record containing only a colour control even if the displayed text is empty.

A single output event too large for the line limit is split across consecutive records at rune boundaries, so concatenating their text reproduces the event exactly and nothing is truncated. The budget is measured against the **encoded** length of the timeline entry `merge` will wrap the record in, because escaping is what consumes it: an escape byte costs six bytes encoded, and coloured output is dense in them.

Records carry `t`, `kind`, and `text` and nothing else, with `kind` always `terminal_output` — a reserved kind (see [`interactions.jsonl`](session-directory.md#interactionsjsonl)). The saved records retain ANSI escape sequences verbatim. `report`, `analyze`, `draft tests`, `map code` and the browser omit complete ANSI CSI sequences when displaying terminal output. See [record a terminal session](../how-to/record-a-terminal-session.md).

**The archival copy.** With an external `-cast`, the importer saves the exact bytes it reads as `terminal.cast`. It stages the archive and records together. If the final archive replacement fails, it rolls back the records and reports any restoration error. Read-only files stay untouched. A replacement preserves the existing file mode and a new file honours the umask. With `-cast` omitted there is no copy.

**Re-running.** `interactions.jsonl` is rewritten whole and atomically: records from an earlier import (identified by their `terminal_output` kind, and nothing else) are dropped, every other line is kept byte-for-byte in its original order, and the new records are appended. So importing the same cast twice yields a byte-identical file, a `record -demo` session's clicks and inputs survive untouched, and a line this importer cannot decode at all is preserved as it stands. A session holds **one** terminal recording: importing a different cast replaces the first one's records and its `terminal.cast`.

**Printed output.** The offset in force and its provenance are printed on every run, so the default is never a silent assumption — one of:

- `from -offset flag` — the explicit flag, which always wins;
- `derived: cast header timestamp − manifest t0 (whole seconds, ±1s)` — taken from the cast header's own timestamp. The caveat is part of the line because the field is an integer in both formats, so the reconstructed clock can sit up to a second adrift of `t0`'s millisecond precision — material against the 2.5-second default join window, which is why the spoken "session start" marker stays the cross-check;
- `default 0: cast header carries no timestamp` — the cast carries no anchor, so the recording is taken to start at `t0`.

The dropped-event counts, the count of records that render empty, and the number of earlier records replaced follow it. Dropped input events are counted on a line of their own, because that count is how you learn a recorder captured keystrokes; the other codes share a line, ordered by code. All of these go to **stderr**, beside the session-inference line; **stdout** carries only `imported N records → <path>`, so a script reads one line.

**Failure modes.** Exit 2 (a wrong invocation, refused before any work): a missing `-session` with no session manifest in the current directory, an explicitly empty `-session` or `-cast`, a stray positional argument, or an unusable `-offset`. Exit 1 (a runtime failure): no `manifest.json`, or one with no usable `t0_epoch_ms` — required on every path, including with an explicit `-offset`, since the records are epoch-millisecond-timed; neither `-cast` nor a `terminal.cast` to fall back on; a `-cast` naming a missing or non-regular file; an unsupported version, a malformed header or event, or a line or file past its bound, each naming the line; a header timestamp at or before the epoch, or a derived offset beyond ±10⁹ seconds, both asking for an explicit `-offset`; a cast holding no importable output — either no output events at all, or output that all rendered empty, each named as such — which refuses rather than erase an earlier import's records; and any size limit the assembled `interactions.jsonl` — or the merged `timeline.jsonl` it implies — would cross. Every exit-1 path above fires before any file in the session changes.

## `testimony merge`

Merges the transcript and interaction stream into `timeline.jsonl`.

```
testimony merge [-session DIR]
```

| Flag | Default | Meaning |
|---|---|---|
| `-session` | *(inferred)* | session directory; when omitted, the current directory if it holds a Testimony session `manifest.json` (see [session directory inference](#session-directory-inference)) |

Terminal records written by [`import`](#testimony-import) merge exactly like any other interaction: they carry no new source type, flag, or schema field.

Behaviour: reads `manifest.json` (required), `transcript.jsonl`, and `interactions.jsonl`; converts interaction epoch-millisecond times to session-relative seconds via `t0_epoch_ms`; writes the time-sorted `timeline.jsonl`; prints `merged N utterances + M events → <path>`. A missing `transcript.jsonl` or `interactions.jsonl` counts as zero records rather than an error, so a default audio-only `record` session (which never writes `interactions.jsonl`) still merges to a speech-only timeline. If the two sources together yield zero entries — missing, empty, or both — and a `timeline.jsonl` from an earlier merge already exists and is non-empty, merge refuses rather than truncate it to zero entries; a session with no timeline yet, or one already empty, still merges to an empty one. When interactions are present, `t0_epoch_ms` is required: without it their epoch-millisecond times cannot be placed on the session clock, so merge fails rather than write a corrupt timeline.

## `testimony report`

Renders `timeline.jsonl` as a Markdown report.

```
testimony report [-session DIR] [-window 2.5]
```

| Flag | Default | Meaning |
|---|---|---|
| `-session` | *(inferred)* | session directory; when omitted, the current directory if it holds a Testimony session `manifest.json` (see [session directory inference](#session-directory-inference)) |
| `-window` | `2.5` | utterance-to-event join window, in seconds |

Behaviour: reads `manifest.json` (required) and `timeline.jsonl`, plus `findings.jsonl` when present (the Findings section; without the file it is a short notice pointing at `analyze` and `review`; if the file exists but cannot be read, the section reports that instead, and the command still exits `0`). A timeline entry whose `src` is neither `speech` nor `event` is refused rather than silently omitted from the rendered record. Attaches each event to the first utterance whose span, widened by the window on both sides, contains it; events matched by no utterance appear as standalone lines. Writes `report.md` into the session directory and prints `wrote <path>`.

## `testimony record`

On macOS, `testimony record` records the microphone. Add `-demo` to capture
browser interactions in the same session. For clicks alone on macOS or
Linux, use [`testimony record clicks`](#testimony-record-clicks).

```
testimony record [-out ~/Testimony/sessions] [-app NAME] [-participant P1] [-commit HASH]
                 [-task ...] [-video|-no-video] [-demo [-addr :8737]]
```

| Flag | Default | Meaning |
|---|---|---|
| `-out` | `~/Testimony/sessions` | root directory for new session folders, created on demand (see [where a new session lands](#where-a-new-session-lands)) |
| `-app` | *(empty)* | application under test; with `-demo`, defaults to the demo app |
| `-participant` | `P1` | participant pseudonym |
| `-commit` | *(empty)* | build/commit hash under test |
| `-task` | *(none)* | a task the participant will attempt; repeat the flag for several tasks. With `-demo` and no `-task`, the demo app's default task is seeded, matching a standalone `record clicks` session |
| `-video` | off | also capture the screen to `screen.mp4` (needs Screen Recording permission) |
| `-no-video` | — | explicitly disable screen capture; this is the default, and it wins when both `-video` and `-no-video` are given |
| `-demo` | off | also serve the instrumented demo app into the same session directory |
| `-addr` | `:8737` | demo server listen address, requires `-demo` |

Behaviour: creates a new session directory named after the current time (`YYYY-MM-DD_HHMMSS`) under the `-out` root and writes `manifest.json` (app, participant, tasks, commit, `t0_epoch_ms` set to now) through the same code path as `record clicks`, refusing the write if long `-task`/`-app` text would push it past its own 1 MiB size limit (see [`session-directory.md`](session-directory.md#manifestjson)). On macOS the command probes devices before starting the session clock, then captures the default microphone to `audio.wav` (16 kHz mono PCM, the canonical ASR input — no re-conversion needed downstream) and, with `-video`, the screen to `screen.mp4`; both recorders need ffmpeg on `PATH`. Audio-only is the default; `-video` opts in. With `-demo` it also serves the demo app so one command captures voice and clicks into the same directory.

The command blocks until interrupted (`Ctrl+C`). On SIGINT/SIGTERM — and on SIGHUP, so closing the terminal window mid-session finalises exactly like Ctrl+C — it sends each recorder an interrupt so it finalises its container, waits up to five seconds, and hard-kills only on timeout. It then validates each recorder's artefact — `audio.wav`, and `screen.mp4` with `-video` — and prints the exact next commands with the real session directory: with a usable `audio.wav` in place it offers `transcribe` → `merge` → `report` without `-audio`, because the recording is already present.

Any of the following leaves the command exiting with status 1, each diagnosed differently, and each appending the recorder's own output for diagnosis:

- A recorder that leaves no usable artefact at all — most often because its macOS permission was never granted, so it blocked on the prompt and captured nothing until it was stopped — names the missing file and points at the exact System Settings pane (Privacy & Security → Microphone, or → Screen Recording).
- A recorder that instead exits on its own before it is asked to stop is diagnosed by when: at start-up with ffmpeg's own permissions-failure signature, the same System Settings pane is named; an early exit without that signature, or an exit after the session was already underway, is reported without a pane pointer, since the cause is not provably a permission.
- A recorder that is still running when asked to stop but does not finalise its container within five seconds is force-killed and flagged as likely truncated or unplayable even when it left data — a microphone recording usually survives a kill intact and is still offered to `transcribe`, but the command still exits 1 to flag the risk.

When there is no usable `audio.wav`, the next-command block omits the bare `transcribe` line and instead keeps `merge` and `report` (interactions may still be captured) and explains how to get audio: on a platform with microphone capture, re-run `record` after granting the permission; either way, transcribe an external recording with `-audio FILE`.

On platforms other than macOS, audio and screen capture are unavailable, and the status output states what was skipped. Without `-demo`, the command exits 0 immediately: it still writes a valid manifest and session directory. With `-demo` it still serves the demo app and captures clicks — the demo server is not macOS-specific — so the command blocks until interrupted exactly as it does on macOS; the next-command block omits the bare `transcribe` line because there is no audio.

## `testimony analyze`

The first-pass analysis layer. `analyze` never calls a model, holds no keys, and adds no network dependency: it *emits* a self-contained analysis request that any assistant (or a human) runs, then *ingests* and validates the JSON answer into `findings.jsonl`.

```
testimony analyze [-session DIR] [-out FILE]      # emit the request
testimony analyze [-session DIR] -ingest FILE [-backend local|cloud] [-model NAME]   # validate the answer → findings.jsonl
```

| Flag | Default | Meaning |
|---|---|---|
| `-session` | *(inferred)* | session directory; when omitted, the current directory if it holds a Testimony session `manifest.json` (see [session directory inference](#session-directory-inference)) |
| `-out` | *(stdout)* | emit mode: write the request to `FILE` instead of stdout |
| `-ingest` | *(off)* | ingest mode: validate the answer JSON at `FILE` (or `-` for stdin) into `findings.jsonl` |
| `-backend` | *(unrecorded)* | ingest mode: record which backend answered the request — `local` or `cloud` |
| `-model` | *(not recorded)* | ingest mode: record the model that answered the request; free text, at most 200 characters, and refused when it renders as nothing (whitespace, invisible characters, or backticks alone) |

`analyze` runs in exactly one mode: emit (no `-ingest`) or ingest (`-ingest`). Combining `-out` and `-ingest` is an error. `-backend` and `-model` belong to ingest alone — emit mutates nothing in the session directory, so there is nothing for them to be recorded against — and passing either in emit mode is a usage error rather than a silently ignored flag. `-model` without `-backend` is a usage error too: the backend is the field that carries the claim, so a model name on its own records nothing about where the request ran. `unrecorded` is not accepted from `-backend`; it is what the absence of the flag records. Emit reads `manifest.json` and `timeline.jsonl`; ingest reads `timeline.jsonl` only. Both hint to run `merge` first when the timeline is missing, and both refuse a timeline whose entries carry a `src` other than `speech` or `event`, or a duplicated entry id — findings cite evidence by id, so a reused one cannot be resolved unambiguously (a `merge`-produced timeline never carries either defect: `merge` refuses a transcript whose utterance ids repeat or collide with the `ev-NNN` event ids it synthesises).

Emit behaviour: writes a single self-contained prompt — the rubric version header (`testimony-analysis/v1`), the second-coder stance, two-pass instructions (segment coding, then session synthesis), the rubric body (five `type` definitions, the `1..4` severity scale, the evidence hard-constraints), the session context (app, participant, tasks), the timeline lines inline, and the required output shape with a worked example. Nothing in the session directory is mutated. The timeline is emitted whole (v1 does not chunk by task boundary; the manifest carries no task timestamps). With `-out FILE` the prompt goes to a file and the command prints `wrote <path>`; otherwise it prints to stdout.

Ingest behaviour: reads the answer from `FILE` (or stdin when `-`), accepting a top-level object with a `findings` array (optionally a `rubric`, which must be a known version) or a bare array. Ingest is the sole validation boundary and never trusts the model. Each finding is decoded with unknown fields disallowed, then checked against every schema rule (see [session directory reference](session-directory.md#findingsjsonl)): id format and uniqueness, `t` within the session, the `type`, `severity`, and `mode` enums, non-empty `evidence` of at most 64 ids with every id real and at least one spoken `utt-*` anchor, a `quote` that is a verbatim substring of one *cited* evidence utterance, and any `ui` selector/route matching a real event. Validation is transactional — all errors are reported at once and nothing is written on any failure. On success every finding is forced to `status: unverified`, `findings.jsonl` is written, and the command prints `validated N findings → <path>`, followed by the birth state and the provenance the run recorded (the exact forms are under **Provenance** below). An answer with no findings (a bare `[]`, `{"findings":[]}`, or a truncated file) is refused rather than written, so it cannot erase a prior `findings.jsonl`; an answer whose findings would together push `findings.jsonl` past the session's 16 MiB total-size limit is refused the same way (see [`session-directory.md`](session-directory.md)). Ingest refuses to overwrite a `findings.jsonl` that already holds verdict records — counting any `kind:"verdict"` line, even one whose value is outside the closed enum.

Transcripts from other tools can retain their original speech IDs through
merge and reporting. For analysis, the quoted speech needs a unique
`utt-` ID such as `utt-001`. If the quote matches speech with a different
ID format, the error names that ID. Correct it in `transcript.jsonl`,
run `testimony merge` and use the corrected ID in the answer.

**Provenance.** Every ingest writes one [provenance record](session-directory.md#findingsjsonl) as the **first** line of `findings.jsonl`, in the same write as the findings, so a findings file always states what produced it. The record carries the rubric version, the backend, the model when one was given, and the date. It is the operator's **declaration**: `analyze` never calls a model and has no way to observe where the emitted request ran, so it records what you tell it.

With neither flag the record states `"backend":"unrecorded"` and the run says so on stderr before it reads the answer, so the choice is visible in the output of the run that made it (stated as an intention, because a run that then fails validation writes nothing):

```
analyze: no -backend given; the provenance will record "backend not recorded"
```

The success line names what was recorded:

```
validated 5 findings → sessions/x/findings.jsonl (all unverified; local backend, model llama3.1:70b)
validated 5 findings → sessions/x/findings.jsonl (all unverified; cloud backend, model not recorded)
validated 5 findings → sessions/x/findings.jsonl (all unverified; backend not recorded, model not recorded)
```

A re-ingest replaces the provenance record together with the findings it accompanies, so a declaration can never outlive the findings it describes. The verdict guard is unchanged and outranks it: once a `findings.jsonl` holds verdicts, no re-ingest may rewrite it — including one whose only purpose is to correct the provenance.

For the fully local route end to end, see [Analyse a session locally](../how-to/analyse-locally.md).

## `testimony draft tests`

The regression-test drafting layer. Like `analyze`, `draft tests` never calls a model, holds no keys, and adds no network dependency: it *emits* a self-contained drafting request that any assistant (or a human) runs, then *ingests* and validates the JSON answer into `tests.jsonl`. A third mode *renders* the accepted drafts as Markdown test cases. The step sits downstream of verification, so only a finding a person already confirmed can be drafted from.

```
testimony draft tests [-session DIR] [-window 10] [-out FILE]   # emit the request
testimony draft tests [-session DIR] -ingest FILE               # validate the answer → tests.jsonl
testimony draft tests [-session DIR] -render [-out FILE]        # render the accepted drafts
```

| Flag | Default | Meaning |
|---|---|---|
| `-session` | *(inferred)* | session directory; when omitted, the current directory if it holds a Testimony session `manifest.json` (see [session directory inference](#session-directory-inference)) |
| `-window` | `10` | emit mode: the event-window half-width in seconds around each finding's cited evidence |
| `-out` | *(stdout)* | emit or render mode: write the document to `FILE` instead of stdout |
| `-ingest` | *(off)* | ingest mode: validate the answer JSON at `FILE` (or `-` for stdin) into `tests.jsonl` |
| `-render` | *(off)* | render mode: write Markdown test cases for the accepted drafts |

`draft tests` runs in exactly one mode: emit (neither `-ingest` nor `-render`), ingest (`-ingest`), or render (`-render`). `-ingest` combines with neither `-out` nor `-render`; `-out` pairs with emit or render. `-window` belongs to emit alone — ingest validates against the findings and render reads only what is on disk — so passing it with `-ingest` or `-render` is a usage error rather than a silently ignored flag. A non-finite `-window` is a usage error too, as it is for `report`; a negative one is legitimate and narrows the window.

Emit reads `manifest.json`, `findings.jsonl`, and `timeline.jsonl`; ingest reads `manifest.json` and `findings.jsonl` only, because drafts are validated against the *findings* rather than re-derived from the timeline; render reads `manifest.json`, `findings.jsonl`, and `tests.jsonl`. Emit hints to run `merge` first when the timeline is missing; every mode hints to run `analyze -ingest` first when there is no `findings.jsonl`, and render and `review tests` hint to run `draft tests -ingest` first when there is no `tests.jsonl`.

**Eligibility.** A finding may be drafted from when its effective status is `confirmed` and its `mode` is not `B`. Effective status is the same computation `review` and `report` use, so a later verdict overriding an earlier one is honoured: a finding confirmed and then rejected is not eligible, and one rejected and then confirmed is. `unverified`, `rejected`, and `duplicate` findings are never eligible — including a `duplicate` whose target is confirmed, since the canonical finding carries the evidence. The finding's `type` is *not* filtered: the request carries it so the model can calibrate, and a draft with nothing to regress against is what the reject decision is for.

Emit behaviour: writes a single self-contained prompt — the rubric version header (`testimony-testdraft/v1`), the proposal stance, the per-field instructions, the rubric body (the field definitions, how to read each finding record, and the hard constraints ingest enforces), the session context (session, app, participant, tasks), then, per eligible finding in id order, a prose header naming its id, type, severity, clock and the date of the verdict that confirmed it, its own record verbatim in a ```jsonl fence, and its event window in a second fence, followed by the required output shape with a worked example. Nothing in the session directory is mutated. With `-out FILE` the prompt goes to a file and the command prints `wrote <path>`; otherwise it prints to stdout.

The **event window** is the only material the steps may be reconstructed from. For each finding it is every timeline entry whose time falls between the earliest cited evidence entry's start minus `-window` and the latest cited entry's end plus `-window`, in time order, speech and events together — the utterances carry the expected behaviour and the events carry the steps. The default half-width is 10 seconds rather than `report`'s 2.5, because a reproduction needs the lead-up and the aftermath and not only the moment: on the bundled sample, 2.5 seconds excludes the one utterance in which the participant states what they expected. A finding whose evidence resolves to no entry falls back to the window around its own `t`. The steps are stated to end at the last cited evidence event at or before the finding's `t`; a cited event after it belongs in `observed`.

Ingest behaviour: reads the answer from `FILE` (or stdin when `-`), accepting a top-level object with a `tests` array (optionally a `rubric`, which must be a known version) or a bare array. Ingest is the sole validation boundary and never trusts the model. Each draft is decoded with unknown fields disallowed, then checked against every schema rule (see [session directory reference](session-directory.md#testsjsonl)): id format and uniqueness, a `finding` that is currently confirmed and not mode `B`, a `session` equal to the manifest's, a non-empty `title` of at most 200 characters, non-empty `steps` of at most 32 non-empty entries, non-empty `expected` and `observed`, a `rationale_quote` equal to the source finding's `quote` byte for byte, and a `severity` equal to the source finding's. Validation is transactional — all errors are reported at once and nothing is written on any failure. On success every draft is forced to `status: proposed`, `tests.jsonl` is written, and the command prints `validated N test drafts → <path> (all proposed)`. An answer with no drafts (a bare `[]`, `{"tests":[]}`, or a truncated file) is refused rather than written, so it cannot erase a prior `tests.jsonl`; so is an answer whose drafts would together push `tests.jsonl` past the session's 16 MiB total-size limit. Ingest refuses to overwrite a `tests.jsonl` that already holds decision records — counting any `kind:"decision"` line, even one whose value is outside the closed enum.

Render behaviour: writes one Markdown test-case block per draft whose effective status is `accepted` or `edited`, in id order, with the latest `edited` decision's fields applied over the draft. `proposed` and `rejected` drafts are omitted: a proposal is not a test, and a rejected draft stays in `tests.jsonl` for the record rather than for the plan. Each block names the source finding and session, the decision and its date, the numbered steps, the expected and observed behaviour, and the participant's quote as the rationale. With `-out FILE` the plan goes to a file and the command prints `wrote <path>`; otherwise it prints to stdout, which is the default because Testimony never writes into the application's repository — where a docs-as-code test plan lives is the operator's choice.

**Loud staging.** Two states are refused at exit 1 — a well-formed invocation whose work cannot be done — with the counts by status and nothing written:

```
testimony: no confirmed findings to draft tests from (5 findings: 0 confirmed, 2 unverified, 1 duplicate, 2 rejected); confirm one with `testimony review -session ~/Testimony/sessions/x` first
testimony: no accepted test drafts to render (3 drafts: 0 accepted, 0 edited, 2 proposed, 1 rejected); accept one with `testimony review tests -session ~/Testimony/sessions/x` first
```

The first applies to emit and to ingest, and on ingest it fires before a byte of the answer is read: with no eligible finding, every draft in the answer would fail the same rule. The second keeps `-out FILE` from truncating an existing test plan into an empty document.

Interactive review offers undecided records only. If all eligible findings or drafts have decisions, a correction requires an explicit finding or test ID. A mode B finding cannot be drafted into a test.

## `testimony map code`

The codebase-mapping layer. Like `analyze` and `draft tests`, `map code` never calls a model, holds no keys, and adds no network dependency: it *emits* a self-contained mapping request that any assistant (or a human) resolves against the application's repository, then *ingests* and validates the JSON answer into `refs.jsonl`. A third mode *renders* an issue draft per mapped finding as Markdown. The step sits downstream of verification, so only a finding a person already confirmed, and only one that carries a selector or route anchor, can be mapped. Resolution is the host's job: the CLI hands over the anchor and the repository path, never greps or reads a router table, and opens the repository only to verify at ingest that a returned path exists and a line is in range. It never writes into the repository.

```
testimony map code [-session DIR] -repo DIR [-window 10] [-out FILE]   # emit the request
testimony map code [-session DIR] -repo DIR -ingest FILE               # validate the answer → refs.jsonl
testimony map code [-session DIR] -render [-out FILE]                  # render an issue draft per mapped finding
```

| Flag | Default | Meaning |
|---|---|---|
| `-session` | *(inferred)* | session directory; when omitted, the current directory if it holds a Testimony session `manifest.json` (see [session directory inference](#session-directory-inference)) |
| `-repo` | *(required for emit and ingest)* | the application's repository root, an existing directory; read only |
| `-window` | `10` | emit mode: the event-window half-width in seconds around each finding's cited evidence |
| `-out` | *(stdout)* | emit or render mode: write the document to `FILE` instead of stdout |
| `-ingest` | *(off)* | ingest mode: validate the answer JSON at `FILE` (or `-` for stdin) into `refs.jsonl` |
| `-render` | *(off)* | render mode: write an issue draft per mapped finding as Markdown |

`map code` runs in exactly one mode: emit (neither `-ingest` nor `-render`), ingest (`-ingest`), or render (`-render`). `-ingest` combines with neither `-out` nor `-render`; `-out` pairs with emit or render. `-window` belongs to emit alone, so passing it with `-ingest` or `-render` is a usage error, and a non-finite `-window` is a usage error too; a negative one is legitimate and narrows the window. `-repo` is required for emit and ingest and refused with `-render`, which reads only what is on disk in the session. A `-repo` that is not an existing directory, or an explicitly empty value, is refused at exit 2. In emit mode an `-out` that resolves inside the session directory is refused at exit 2 as well: the request names the repository's absolute path, and a session directory is an exchange unit, so the request must live outside it.

Emit reads `manifest.json`, `findings.jsonl`, and `timeline.jsonl`; ingest reads `manifest.json`, `findings.jsonl`, and the repository (existence and line counts only); render reads `manifest.json`, `timeline.jsonl`, `findings.jsonl`, and `refs.jsonl`. Emit and render hint to run `merge` first when the timeline is missing; every mode hints to run `analyze -ingest` first when there is no `findings.jsonl`; render and `review refs` hint to run `map code -ingest` first when there is no `refs.jsonl`.

**Eligibility.** A finding may be mapped when its effective status is `confirmed`, its `mode` is not `B`, and its `ui` carries a non-empty `selector` or `route`. Effective status is the same computation `review`, `report`, and `draft tests` use, so a later verdict overriding an earlier one is honoured. `unverified`, `rejected`, and `duplicate` findings are never eligible, and neither is a confirmed finding with no anchor: a terminal-session finding carries no `ui`, so a session of terminal findings has nothing `map code` can hand over.

Emit behaviour: writes a single self-contained prompt: the rubric version header (`testimony-coderefs/v1`), the proposal stance, the per-field instructions, the rubric body (field definitions, how to read each finding record, and the hard constraints ingest enforces), the repository path as the host will open it, the session context (session, app, participant, tasks), then, per eligible finding in id order, a prose header naming its id, type, severity, clock, selector and route, and the date of the verdict that confirmed it, its own record verbatim in a ```jsonl fence, and its event window in a second fence, followed by the required output shape with a worked example. The repository path is the one place an absolute local path appears in an emitted request; it is written to stdout or to an `-out` outside the session directory, and the command refuses an `-out` inside it. Nothing in the session directory is mutated. With `-out FILE` the prompt goes to a file and the command prints `wrote <path>`; otherwise it prints to stdout.

The **event window** is the same one `draft tests` emits, computed by the same helper: every timeline entry between the earliest cited evidence entry's start minus `-window` and the latest cited entry's end plus `-window`, in time order.

Ingest behaviour: reads the answer from `FILE` (or stdin when `-`), accepting a top-level object with a `refs` array (optionally a `rubric`, which must be a known version) or a bare array. Ingest is the sole validation boundary and never trusts the model. Each reference is decoded with unknown fields disallowed (a `confidence` field is refused, because ingest cannot validate a model-asserted word), then checked against every schema rule (see [session directory reference](session-directory.md#refsjsonl)): id format and uniqueness, a `finding` that is currently confirmed and carries an anchor, a `session` equal to the manifest's, a `role` in the closed set, a `path` that is repo-relative and names an existing regular file under `-repo`, and, when a `line` is given, a line within that file's length. Validation is transactional: all errors are reported at once and nothing is written on any failure. On success every reference is forced to `status: proposed`, `refs.jsonl` is written, and the command prints `validated N references → <path> (all proposed)`. An answer with no references (a bare `[]`, `{"refs":[]}`, or a truncated file) is refused rather than written, so it cannot erase a prior `refs.jsonl`; so is an answer carrying more than 1000 references, refused before any is checked because each check reads the repository, and an answer whose references would together push `refs.jsonl` past the session's 16 MiB total-size limit. The `path` written to `refs.jsonl` is the checked form: control and invisible characters stripped and surrounding whitespace trimmed, so the record names the file the boundary opened. Ingest refuses to overwrite a `refs.jsonl` that already holds decision records, counting any `kind:"decision"` line, even one whose value is outside the closed enum.

**The path rule.** A model answer is untrusted input naming a filesystem path the CLI will open, so the check is a containment check rather than a string check. The path must be non-empty, at most 512 bytes, use forward slashes, carry no leading `/` or drive letter, and contain no empty, `.`, or `..` segment. It is then joined to `-repo` and must still lie inside it; the parent directory is resolved through any symlinks and must still lie inside the resolved repository, so a path through a symlinked directory pointing outside is refused; and the final component is inspected without following symlinks, so a symlink there is refused as not a regular file, as is a directory or a missing file. When `line` is given the file is read, up to 16 MiB, and its lines counted (`\n`-terminated lines plus an unterminated last line); a file over that bound is refused for a line check and can be referenced without a line.

Render behaviour: writes one Markdown block per mapped finding (a finding that at least one reference names), in finding-id order: a heading derived from the finding's id, type, and the first clause of its quote; its severity, anchor, and clock; the participant's quote; the reproduction steps derived from the event window (one orientation line from the first event's route, then one imperative line per interaction event at or before the finding's `t`, naming the selector where the event carries one); and every reference for the finding with its role and current status, so a draft rendered before review is visibly unreviewed. Review does not gate the render. The title and steps are derived by the CLI, not the model, so the render works from the records alone and cannot invent a step. With `-out FILE` the drafts go to a file and the command prints `wrote <path>`; otherwise they print to stdout, which is the default because Testimony never files an issue and never writes into the application's repository.

**Loud staging.** Two states are refused at exit 1, a well-formed invocation whose work cannot be done, with the counts by status and nothing written:

```
testimony: no mappable finding in 5 findings: 1 confirmed (0 with a selector or route), 3 unverified, 0 duplicate, 1 rejected; a finding is mappable when its verdict is confirmed and it carries a selector or route (confirm one with `testimony review -session ~/Testimony/sessions/x` first)
testimony: no mapped finding to render (1 references: 0 accepted, 1 proposed, 0 rejected, none naming a finding in findings.jsonl); ingest a mapping answer with `testimony map code -session ~/Testimony/sessions/x -repo DIR -ingest FILE` first
```

The first applies to emit and to ingest, and on ingest it fires before a byte of the answer is read. The anchored count beside the confirmed count tells a session with no confirmed finding from one whose confirmed findings carry no selector or route. The second keeps `-out FILE` from truncating an existing file into an empty document.

A verdict cannot add a selector or route or make a mode B finding eligible. A `refs.jsonl` with human decisions cannot be replaced by ingest.

## `testimony review`

`testimony review` defaults to `testimony review findings`. Each decision
appends a record to the corresponding file, preserving the original
proposal and the full decision history.

| Queue | Decisions | File |
|---|---|---|
| `review findings` | Confirm, reject or mark as a duplicate | `findings.jsonl` |
| `review tests` | Accept, edit or reject a test draft | `tests.jsonl` |
| `review refs` | Accept or reject a proposed code reference | `refs.jsonl` |

```
testimony review [findings|tests|refs] [-session DIR] [-guided]
testimony review refs [-session DIR] [-guided] [-repo DIR]
testimony review [findings] [-session DIR] -finding F-NNN -verdict confirmed|rejected|duplicate-of-F-NNN
testimony review tests [-session DIR] -test T-NNN -decision accepted|rejected
testimony review tests [-session DIR] -test T-NNN -decision edited -edit FILE
testimony review refs [-session DIR] -ref R-NNN -decision accepted|rejected
```

| Flag | Default | Meaning |
|---|---|---|
| `-session` | *(inferred)* | session directory; when omitted, the current directory if it holds a Testimony session `manifest.json` (see [session directory inference](#session-directory-inference)) |
| `-guided` | *(off)* | explain choices and confirm each decision in a terminal |
| `-kind` | `findings` | alternative to naming a queue after `review`. Accepts `findings`, `tests` or `refs` |
| `-finding` | *(interactive)* | finding to judge (`F-NNN`) in `review findings` |
| `-verdict` | *(interactive)* | `confirmed`, `rejected` or `duplicate-of-F-NNN` in `review findings` |
| `-test` | *(interactive)* | test draft to judge (`T-NNN`) in `review tests` |
| `-decision` | *(interactive)* | `accepted` or `rejected` in `review tests` and `review refs`. Only `review tests` accepts `edited` |
| `-edit` | *(off)* | replacement fields as a JSON object at `FILE` (or `-` for stdin) with `review tests -decision edited` |
| `-ref` | *(interactive)* | reference to judge (`R-NNN`) in `review refs` |
| `-repo` | *(off)* | application's repository root for interactive `review refs`. Testimony reads the source around each reference's line |

`testimony review tests` and `testimony review -kind tests` select the same
queue. Giving both a queue name and `-kind` exits with status 2, even if
the names match. An unknown queue, a flag for another queue, a malformed
finding, test or reference ID or an invalid decision also exits with status 2.
`-decision edited` requires `-edit`. Other decisions forbid it. `-repo`
requires an existing directory and is incompatible with `-ref`.

The guided walk requires terminal input and output. It accepts a number,
the first letter or the full name of a choice. `?` explains the controls.
Enter skips the current item. A duplicate includes its target in the
confirmation and an edited draft shows a preview. To save, type `y` or
`yes` and press Enter. If input ends before Enter, the item stays pending.
At confirmation, an empty line or `b` returns to the same item. Going back
from an edit shows the original draft again. `q` ends the walk with the
current item pending. Earlier decisions remain in the session.

`-guided` is incompatible with `-finding`, `-verdict`, `-test`, `-decision`,
`-edit` and `-ref`. It accepts `-repo` with `review refs`. Ordinary interactive
review keeps its single-letter prompts and saves each valid choice directly.

Both interactive modes check that the item is still pending before saving.
If another reviewer decides it first, the command stops and leaves their
decision in place. To correct a decision, use the explicit `-finding`,
`-test` or `-ref` option. A test draft or code reference that names a
different session from the manifest is refused. Records without a session
identifier remain readable.

If a prompt cannot be displayed or an answer cannot be read, review stops with status 1 without saving a decision for that prompt. Normal end of input ends the walk. If the command saves a decision but cannot print its confirmation, the error identifies the saved decision. There is no need to enter it again.

### `review findings` (the default)

Behaviour: loads findings and existing verdicts (hinting to run `analyze -ingest` first when there is no `findings.jsonl`) and computes each finding's effective status (every finding starts `unverified`; the last verdict for a finding wins).

Interactive (`review -session DIR`): walks the `unverified` findings in id order, printing each finding's id, type, severity, clock, quote, and anchor, then prompting `[c]onfirm [r]eject [d]uplicate-of [s]kip [q]uit`; `d` asks for the canonical `F-NNN`. Each decision appends a verdict record stamped with today's date. Interactive mode is gated on stdin being a character device — true for an interactive terminal, but also for `/dev/null`, so this is not simply "not a terminal". When stdin is a pipe or a redirected regular file, `review` prints a one-line notice and exits 0 instead of walking, so CI never blocks; redirected from `/dev/null` (`< /dev/null`) it still enters the walk and immediately reaches end of input, since redirection makes stdin the character device itself rather than a pipe reading from it.

Non-interactive (`-finding F-003 -verdict confirmed`, or `-verdict duplicate-of-F-002`): validates that the finding exists, the verdict parses, and any duplicate target exists and differs; appends one verdict record and prints a one-line confirmation. A verdict may be appended even when one already exists (append-only correction; the latest wins), unless appending it would push `findings.jsonl` past the session's 16 MiB total-size limit, which both interactive and non-interactive `review` refuse (see [`session-directory.md`](session-directory.md)). The stored verdict enum is exactly `confirmed | rejected | duplicate`; `duplicate-of-F-NNN` is stored as `verdict: "duplicate"` with `of: "F-NNN"`.

### `review tests`

Behaviour: loads the test drafts and existing decisions (hinting to run `draft tests -ingest` first when there is no `tests.jsonl`) and computes each draft's effective status — every draft starts `proposed`, decision records apply in file order, and the last one for a draft wins. A decision naming an unknown draft, or carrying a value outside the closed enum, is ignored rather than applied, so a draft never vanishes from both the walk and the plan.

Interactive (`review tests -session DIR`): walks the `proposed` drafts in id order, printing each draft's id, its source finding with that finding's type, severity and clock, the title, the numbered steps, the expected and observed behaviour, and the participant's quote, then prompting `[a]ccept [e]dit [r]eject [s]kip [q]uit`. `e` asks for each editable field in turn showing the current value; a blank answer keeps it, and `steps` are read one per line until a blank line. A pass through the prompts that changes nothing prints `no changes; recorded as accepted.` and records `accepted`, because an `edited` decision with an empty edit records a change that did not happen. The character-device gate is the same as the findings walk's.

Non-interactive (`review tests -test T-001 -decision accepted`): validates that the draft exists and the decision parses, appends one decision record, and prints `recorded: T-001 accepted (<date>)`. `-decision edited` requires `-edit FILE` (or `-` for stdin), a JSON object holding the replacement fields — a subset of `title`, `steps`, `expected`, and `observed` with at least one member, each held to the draft's own rule for that field:

```json
{"title":"Saving a display name gives no confirmation","steps":["Open #general.","Click Save."]}
```

Each supplied edit field must occur once and have a non-null value. An edit naming `id`, `finding`, `session`, `severity` or `rationale_quote` fails. Review cannot change a draft's link to its evidence. Any decision, including a rejection, blocks `draft tests -ingest` for that file. A [corrected draft](../how-to/draft-regression-tests.md#4-review-the-drafts) requires a separate working copy.

A later decision for the same draft takes precedence. [`draft tests -render`](#testimony-draft-tests) includes accepted and edited drafts in the test plan.

### `review refs`

Behaviour: loads the references and existing decisions (hinting to run `map code -ingest` first when there is no `refs.jsonl`) and computes each reference's effective status: every reference starts `proposed`, decision records apply in file order, and the last one for a reference wins. A decision naming an unknown reference, or carrying a value outside the closed enum, is ignored rather than applied.

Interactive (`review refs -session DIR [-repo DIR]`): walks the `proposed` references in id order, printing each reference's id, path, line and role, the finding it resolves, that finding's quote, anchor and clock, and, when `-repo` is given, the numbered source lines around the reference's line (two either side, the referenced line marked `>`), then prompting `[a]ccept [r]eject [s]kip [q]uit`. The source is read through the same containment rule ingest applies and never written; a path that fails it, or a file too large to show, prints a one-line note in place of the snippet and the walk continues. The character-device gate is the same as the findings walk's.

Non-interactive (`review refs -ref R-001 -decision accepted`) validates that the reference exists and the decision parses, appends one decision record and prints `recorded: R-001 accepted (<date>)`. Review cannot edit a reference's `finding`, `session` or `path`. Any decision, including a rejection, blocks `map code -ingest` for that file. A [corrected reference](../how-to/map-findings-to-code.md#4-review-the-references) requires a separate working copy.

A later decision for the same reference takes precedence. [`map code -render`](#testimony-map-code) lists every reference under the finding's suspected files, whatever its status.

## `testimony --version`

Prints `testimony <version>` with the version stamped at release, or
`testimony dev` for an unstamped build. The command also accepts the
spellings `testimony version` and `testimony -version`.

## `testimony --help`

`testimony --help` prints a short overview. `testimony <verb> [noun] --help`
prints the flags for one command. Both write to standard output and exit
with status 0 without running the command.

```sh
testimony --help
testimony record --help
testimony review refs --help
```

`testimony help`, `testimony -h` and `testimony -help` also print the overview.
`testimony help report` gives the same help as `testimony report --help`.

## Command aliases

| Command | Alias |
|---|---|
| `testimony open` | `testimony ui` |
| `testimony record clicks` | `testimony demo` |
| `testimony draft tests` | `testimony draft-tests` |
| `testimony map code` | `testimony map` |
