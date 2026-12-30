# Session directory reference

The session library is the parent folder. Each session has its own folder
inside it. The [default library](cli.md#where-a-new-session-lands) is
`~/Testimony/sessions`. The `-out DIR` option on `open`, `sample`, `record`
and `record clicks` selects another library.

| Created by | Folder name | Contents |
|---|---|---|
| `record` or `record clicks` | `YYYY-MM-DD_HHMMSS` | Manifest and the selected capture files |
| **Save session** or **Import session** | `session-` and a unique suffix | Manifest, selected evidence and a timeline when a transcript or interaction log is present |
| `sample` or **Explore a sample session** | `sample-` and a unique suffix | Synthetic example with narration, screen recording, transcript, interactions, timeline, five findings, test drafts, references and a report |

The browser lists direct subfolders with a readable manifest and a non-empty
session ID. It ignores hidden folders and symbolic links. **Session details**
shows the folder name. A session can contain any of the following files,
depending on the evidence and the steps completed.

```text
manifest.json        Session details and start time
audio.wav            Microphone audio or converted recording
audio.offset.json    Difference between the audio and session clocks
screen.mp4           Screen recording in MP4 format
screen.webm          Screen recording in WebM format
events.rrweb.jsonl   Raw page replay events
terminal.cast        Original terminal recording
interactions.jsonl   Interface events and imported terminal output
transcript.jsonl     Timed speech
timeline.jsonl       Speech and events on the same clock
findings.jsonl       Analysis provenance, findings and verdicts
tests.jsonl          Regression test drafts and decisions
refs.jsonl           Code references and decisions
report.md            Markdown report
```

## Recordings and permissions

`audio.wav` contains mono audio at 16 kHz. A browser recording stores
microphone sound separately from the selected tab or window. The browser
chooses WebM or MP4. Command-line `record -video` writes MP4. Browser
playback prefers MP4 when both files have recognised headers. Playback
also depends on the browser’s codec support. Video starts at session time
zero. Narration uses the [audio offset](#audiooffsetjson).

Testimony requests owner-only permissions (`0700`) for new library and
session folders. The system’s file creation mask can restrict these
permissions further. Existing folders keep their permissions. Files
copied out of the session may be readable by other people. Access through
the running [local interface](../explanation/privacy.md#the-privacy-boundary)
is separate from folder permissions.

## File formats and limits

Each `.jsonl` file contains one JSON value per line. Readers ignore blank
lines. The examples below show individual records. A JSON Lines file
contains those records directly, without an enclosing array.

| File or input | Limit |
|---|---|
| `manifest.json` | 1 MiB |
| `audio.offset.json` | 64 KiB |
| `interactions.jsonl`, `transcript.jsonl`, `timeline.jsonl`, `findings.jsonl`, `tests.jsonl`, `refs.jsonl` | 4 MiB per line and 16 MiB per file, including appended reviews |
| `events.rrweb.jsonl` | 4 MiB per record, no 16 MiB total limit |
| `terminal.cast` | 16 MiB per line and 64 MiB per file |
| Application and participant ID in the browser | 160 UTF-16 code units per field |
| Tasks in the browser | 3,000 UTF-16 code units in total |
| Session details sent by the browser | 16 KiB of JSON |
| Browser audio import | 256 MiB for the source file and two hours of decoded audio |
| Browser recording | Two hours of audio and up to 512 MiB of video |
| Browser video import | 512 MiB, with separate microphone audio |
| JSON answer for findings, test drafts or code references | 16 MiB per answer |

The limits apply independently. A merged timeline can exceed its limit
even when both source files fit. A write that exceeds the limit fails.
A complete [session export](#session-exports) includes raw captures and
recordings when present.

## `manifest.json`

A single JSON object describes the session. The start time anchors all
events to the same clock. For example, a click 19,200 milliseconds after
the start appears at 19.2 seconds on the timeline.

`relative_seconds = (epoch_ms − t0_epoch_ms) / 1000`

| Field | Type | Required | Meaning |
|---|---|---|---|
| `session` | string | yes | original directory name, retained as the session ID in working copies |
| `app` | string | no | application under test |
| `commit` | string | no | build or commit identifier of the app |
| `participant` | string | no | participant pseudonym, e.g. `"P1"` |
| `t0_epoch_ms` | integer | yes | session start, epoch milliseconds — the shared clock anchor |
| `tasks` | array of strings | no | tasks given to the participant |
| `notes` | string | no | free-form notes |

Browser recordings use the start of capture. Browser imports with an
interaction log use the supplied start time. Other browser imports use
the time of import. A blank participant ID in the browser becomes `P1`.

```json
{
  "session": "sample-session",
  "app": "testimony demo",
  "participant": "P1",
  "t0_epoch_ms": 1784300400000,
  "tasks": ["Change your display name and save it"]
}
```

## `interactions.jsonl`

Each line contains one event. The demo, an instrumented application or
a terminal import supplies the events. Times are milliseconds since the
Unix epoch.

| Field | Type | Required | Meaning |
|---|---|---|---|
| `t` | integer | yes | event time in Unix milliseconds, positive and within 1 billion seconds of `t0_epoch_ms` |
| `kind` | string | yes | event kind, e.g. `"click"`, `"input"` |
| `selector` | string | no | element anchor, ideally `[data-testid=...]` |
| `text` | string | no | short element label (demo capture truncates to 40 characters) |
| `value` | string | no | new value for input events. The demo keeps up to 80 characters and sends `"true"` or `"false"` for checkboxes |
| `route` | string | no | route or hash at the time of the event |

```json
{"t":1784300419200,"kind":"click","selector":"[data-testid=save-btn]","text":"Save","route":"#general"}
```

Applications can choose their own event kinds. The CLI reserves
`terminal_output` for `testimony import`. Each import replaces every event
with that kind, including any posted by an application. It preserves the
other records byte for byte.

A `terminal_output` record carries `t`, `kind`, and `text` and nothing else. Its `text` ends in a newline for a complete line, may hold several carriage-return-separated frames of a progress line and retains ANSI escape sequences verbatim. A single output event too large for the JSONL line limit is split across consecutive records, each carrying the time of the event whose data it opens with, so concatenating their `text` reproduces the output exactly.

Reports, issue drafts, model requests, and the browser omit complete
terminal controls within each `terminal_output` text field.

- Colour and cursor controls (CSI) begin with `ESC [` or `U+009B`.
- Window titles and hyperlink metadata (OSC) begin with `ESC ]` or
  `U+009D` and end on the same line with `BEL`, `ESC \`, or `U+009C`.

Visible link labels and literal text such as `[34m` remain. Incomplete or
split sequences can leave text in the display. The browser also filters
invisible formatting and displays terminal line breaks as newlines.
These rules leave `terminal.cast`, `interactions.jsonl`, and `timeline.jsonl`
unchanged.

```json
{"t":1784300398520,"kind":"terminal_output","text":"ls --color\r\n"}
```

## `transcript.jsonl`

Each line contains one utterance. Testimony rounds generated times to two
decimal places after adding the audio offset. Imported transcripts already
use session-relative seconds. The participant ID in the manifest and the
speaker label on an utterance are independent.

The **Required** column applies to imports. `transcribe` generates IDs
in order, trims surrounding whitespace, and drops segments with no
visible text. `merge` preserves imported text, including whitespace
and blank values. It leaves a missing ID or text field empty. Supply
a unique `utt-*` ID for each utterance you want to cite in findings.

| Field | Type | Required | Meaning |
|---|---|---|---|
| `id` | string | no | utterance ID such as `utt-001`. Non-empty IDs must be unique after text cleaning and must not collide with generated event IDs |
| `t0` | number | yes | utterance start in session-relative seconds, within ±1 billion seconds |
| `t1` | number | no | utterance end in session-relative seconds, within ±1 billion seconds. `merge` uses `t0` for a missing or earlier end |
| `speaker` | string | no | speaker label. `transcribe` uses `P1` when the engine supplies none |
| `text` | string | no | utterance text |
| `words` | array | no | word timings from WhisperX. Each entry contains `w` (word) and `t` (start in seconds). Words with no visible text or timestamp are omitted, as are non-finite times and times outside ±1 billion seconds before or after applying the offset |

```json
{"id":"utt-003","t0":16,"t1":21,"speaker":"P1","text":"Typing feels fine. Now I expect this save button to confirm somehow.","words":[{"w":"Typing","t":16},{"w":"feels","t":16.42}]}
```

## `audio.offset.json`

The offset is the number of seconds added to an audio timestamp to place
it on the session clock. A recording that starts five seconds after the
session has an offset of `5`. One that starts five seconds early has `-5`.

`transcribe -audio FILE` writes this file for an external recording. The
browser writes it for an explicit audio offset on import. A later
`transcribe` using `audio.wav` reads the stored value. Without the file,
the default is zero. An explicit `-offset` updates an existing offset file.
With the session’s own audio and no offset file, it applies to that run only.

An unreadable or malformed offset prevents automatic reuse. The CLI
accepts an explicit `-audio` or `-offset` to correct the value. It refuses
to read or overwrite a symbolic link. The browser disables audio playback
when it cannot read the offset.

| Field | Type | Required | Meaning |
|---|---|---|---|
| `offset_seconds` | number | yes | seconds added to the audio clock, within ±1 billion seconds |
| `provenance` | string | no | how the offset was obtained, for the operator |

## `events.rrweb.jsonl`

Each line stores one raw [rrweb](https://github.com/rrweb-io/rrweb) event.
These can include page snapshots, changes to page content and pointer
movements. The demo loads the recorder from a public content delivery
network. If the script is unavailable, the archive stays empty and
`interactions.jsonl` still records actions. The timeline uses the actions.
The browser plays video for screen replay. The complete ZIP includes
the raw archive.

## `terminal.cast`

This is the original [asciicast](https://docs.asciinema.org/manual/asciicast/v2/)
recording, in version 2 or 3 as declared by its header.
`testimony import -cast FILE` copies the recording byte for byte.
Omitting `-cast` reuses the saved file, for example when correcting the
time offset.

The timeline uses terminal output. The raw recording also retains any
recorded input, including keystrokes. **The complete ZIP includes this
file**, even when those events are absent from the timeline.

## `timeline.jsonl`

Each line contains one speech or event entry on the session clock.
`merge` sorts entries by `t`, preserving input order within each source
for equal times. Speech comes first when the two sources share a timestamp.
The report and analysis request use this timeline.

| Field | Type | Required | Meaning |
|---|---|---|---|
| `t` | number | yes | entry time in session-relative seconds, within ±1 billion seconds |
| `src` | string | yes | `"speech"` or `"event"` |
| `id` | string | yes | the transcript ID for speech (empty if omitted on import) or an event ID assigned in input order (`ev-001`, `ev-002`, …) |
| `payload` | object | yes | source-dependent, see below |

For speech, `t` is the utterance start. The payload contains `t1` (the end, within ±1 billion seconds), `speaker`, `text` and any aligned `words`.

For an event, the payload contains `kind` and any non-empty `selector`, `text`, `value` and `route` fields.

```json
{"t":16,"src":"speech","id":"utt-003","payload":{"speaker":"P1","t1":21,"text":"Typing feels fine. Now I expect this save button to confirm somehow.","words":[{"w":"Typing","t":16},{"w":"feels","t":16.42}]}}
{"t":19.2,"src":"event","id":"ev-003","payload":{"kind":"click","route":"#general","selector":"[data-testid=save-btn]","text":"Save"}}
```

## `findings.jsonl`

`testimony analyze -ingest` and **Import findings** check the answer against
the timeline. The file contains one provenance record, a record for each
finding and any verdicts. `testimony review`, `testimony review findings`
and the browser append verdicts. They preserve the original findings and
earlier verdicts.

Use the same version of Testimony to import and review findings.
The v0.4.0 reader counts the provenance line as an extra unverified finding.

The three answer types use the same input rules. An answer contains a
non-empty array on its own or an object with a `findings`, `tests` or
`refs` array as appropriate. An optional `rubric` names a recognised
version. Repeated array or rubric keys are invalid. Other top-level
metadata is ignored. Individual records reject unknown and repeated
fields. The stored status comes from Testimony.

**Provenance record**

The first line identifies the rubric, the date and the declared source
of the answer. The CLI records the supplied backend and model. The
browser records `unrecorded` with no model. Neither interface contacts
the answering model or verifies where it runs.

| Field | Type | Required | Meaning |
|---|---|---|---|
| `kind` | string | yes | literal `"provenance"` (the discriminator) |
| `rubric` | string | yes | the rubric version ingest enforced — always the version `analyze` itself pins, never the version the answer claimed |
| `backend` | string | yes | `local`, `cloud` or `unrecorded`. The last is the default when `-backend` is absent |
| `model` | string | no | name supplied with `-model`, up to 200 characters |
| `at` | string | yes | ingest date, ISO `YYYY-MM-DD` |

```json
{"kind":"provenance","rubric":"testimony-analysis/v1","backend":"local","model":"llama3.1:70b","at":"2026-09-15"}
{"kind":"provenance","rubric":"testimony-analysis/v1","backend":"unrecorded","at":"2026-09-15"}
```

The two examples are alternatives. Readers accept the provenance record
anywhere in the file and ignore an unknown backend. Two records with
recognised backends are ambiguous and cause an error. With no usable
record, the report shows `Provenance: not recorded`.

A CLI import replaces the provenance and findings together. A verdict
prevents replacement. Browser import requires a session without an
existing findings file.

**Finding record**

For quote comparisons, Testimony replaces tabs with spaces and removes
control characters, Unicode formatting characters, and line and paragraph
separators from both texts. Case and ordinary spaces still matter.

| Field | Type | Required | Meaning |
|---|---|---|---|
| `id` | string | yes | unique ID with an `F-` prefix and three digits, e.g. `F-001` |
| `t` | number | yes | time in session-relative seconds, from zero or the earliest negative entry to the latest utterance end or event time |
| `type` | string | yes | one of `bug`, `friction`, `inconsistency`, `preference`, `idea` |
| `severity` | integer | yes | severity from `1` (cosmetic) through `2` (minor), `3` (major) and `4` (blocker) |
| `mode` | string | no | `A` (your application, the default) or `B` (a third-party application used as a reference). Test drafting and code mapping exclude `B` findings. |
| `quote` | string | yes | a non-blank passage from a single cited `utt-*` utterance after text cleaning. A quote cannot span utterances |
| `evidence` | array of strings | yes | one to 64 timeline IDs, with at least one cited utterance (`utt-*`) |
| `ui` | object | no | optional `selector` and `route` values, each matching an event on the timeline |
| `status` | string | yes | always `"unverified"` on ingest |

```json
{"id":"F-001","t":22,"type":"bug","severity":3,"mode":"A","quote":"I clicked save and nothing happened","evidence":["utt-004","ev-003","ev-004"],"ui":{"selector":"[data-testid=save-btn]","route":"#general"},"status":"unverified"}
```

**Verdict record**

| Field | Type | Required | Meaning |
|---|---|---|---|
| `kind` | string | yes | literal `"verdict"` (the discriminator) |
| `finding` | string | yes | an existing finding ID in the file |
| `verdict` | string | yes | one of `confirmed`, `rejected`, `duplicate` |
| `of` | string | when `duplicate` | an existing finding ID, different from `finding` |
| `at` | string | yes | verdict date, ISO `YYYY-MM-DD` |

```json
{"kind":"verdict","finding":"F-001","verdict":"confirmed","at":"2026-07-17"}
{"kind":"verdict","finding":"F-005","verdict":"duplicate","of":"F-001","at":"2026-07-17"}
```

A finding starts as `unverified`. The last verdict in file order determines its current status.

## `tests.jsonl`

`testimony draft tests -ingest` checks drafts against `findings.jsonl`.
At import, each draft must refer to a confirmed finding for the
application under test. Each draft starts as `proposed` and has no
`kind` field. `testimony review tests` appends a `decision` record for
each review, preserving the original draft and its history.

**Draft record**

| Field | Type | Required | Meaning |
|---|---|---|---|
| `id` | string | yes | unique ID with a `T-` prefix and three digits, e.g. `T-001` |
| `finding` | string | yes | the ID of a confirmed finding in `findings.jsonl` with a mode other than `B` |
| `session` | string | yes | equal to the manifest's `session`, so the link survives the line being copied out of the session directory |
| `title` | string | yes | non-empty title naming the defect, up to 200 characters |
| `steps` | array of strings | yes | one to 32 non-empty steps in reproduction order |
| `expected` | string | yes | non-empty description of the expected behaviour |
| `observed` | string | yes | non-empty description of the observed behaviour |
| `rationale_quote` | string | yes | the entire source finding’s `quote` after the same [text cleaning](#findingsjsonl) on both sides |
| `severity` | integer | yes | **equal** to the source finding's `severity`, so triage order survives the hand-off unaltered |
| `status` | string | yes | `"proposed"` on import, even if the answer omits the field or supplies another value |

```json
{"id":"T-001","finding":"F-001","session":"sample-session","title":"Saving gives no confirmation","steps":["Open #general in the settings prototype.","Change the display name to Alice.","Click the Save button ([data-testid=save-btn])."],"expected":"The save is confirmed on screen — a toast, or the button briefly disabled.","observed":"Nothing visibly changes, so there is no way to tell the save landed.","rationale_quote":"I clicked save and nothing happened","severity":3,"status":"proposed"}
```

**Decision record**

| Field | Type | Required | Meaning |
|---|---|---|---|
| `kind` | string | yes | literal `"decision"` (the discriminator) |
| `test` | string | yes | an existing draft ID in the file |
| `decision` | string | yes | one of `accepted`, `edited`, `rejected` |
| `at` | string | yes | decision date, ISO `YYYY-MM-DD` |
| `edit` | object | when `edited` | one or more of `title`, `steps`, `expected` and `observed`. Each replacement follows the original field’s rules |

```json
{"kind":"decision","test":"T-001","decision":"accepted","at":"2026-09-12"}
{"kind":"decision","test":"T-003","decision":"edited","at":"2026-09-12","edit":{"title":"Saving a display name gives no confirmation","steps":["Open #general.","Click Save."]}}
```

The `edit` object accepts only `title`, `steps`, `expected` and `observed`. An edit cannot change the link to the finding or session. Any decision, including a rejection, prevents ingest from replacing `tests.jsonl`. A [corrected link](../how-to/draft-regression-tests.md#4-review-the-drafts) requires a separate working copy with the same session ID.

The last decision for a draft determines its status.
`testimony draft tests -render` includes accepted and edited drafts.
For an edited draft, the renderer applies the last edit to the
original fields. Edits do not
accumulate across decisions.

## `refs.jsonl`

`testimony map code -ingest` validates up to 1,000 references per answer
against the findings and the application’s repository. Each reference
starts as `proposed` and has no `kind` field. The CLI removes control and
invisible characters and trims surrounding whitespace from the path
before checking it. The record contains the checked, repository-relative
path. The mapping request also contains the absolute repository path.

`testimony review refs` appends a `decision` record for each review,
preserving the original references and their history.

**Reference record**

| Field | Type | Required | Meaning |
|---|---|---|---|
| `id` | string | yes | unique ID with an `R-` prefix and three digits, e.g. `R-001` |
| `finding` | string | yes | the ID of a confirmed finding in `findings.jsonl` with a mode other than `B` and a non-empty `selector` or `route` in `ui` |
| `session` | string | yes | equal to the manifest's `session`, so the link survives the line being copied out of the session directory |
| `path` | string | yes | repository-relative path of up to 512 bytes with forward slashes. No leading slash, drive letter, empty segment, `.` or `..`. The target must be a regular file inside the repository. A symbolic link as the final component or a directory link leading outside the repository is invalid |
| `line` | integer | no | line number starting at 1, up to the file’s line count. The count includes an unterminated last line and reads at most 16 MiB. The field is absent for a whole-file reference |
| `role` | string | yes | `owner` (renders the element), `handler` (handles the interaction), `route` (defines the route) or `test` (exercises it). Review determines whether the role is correct |
| `status` | string | yes | `"proposed"` on import, even if the answer omits the field or supplies another value |

```json
{"id":"R-001","finding":"F-001","session":"sample-session","path":"src/settings/ProfileForm.tsx","line":46,"role":"owner","status":"proposed"}
```

**Decision record**

| Field | Type | Required | Meaning |
|---|---|---|---|
| `kind` | string | yes | literal `"decision"` (the discriminator) |
| `ref` | string | yes | an existing reference ID in the file |
| `decision` | string | yes | one of `accepted`, `rejected` |
| `at` | string | yes | decision date, ISO `YYYY-MM-DD` |

```json
{"kind":"decision","ref":"R-001","decision":"accepted","at":"2026-09-16"}
```

References have no `edited` decision or edit payload. Review cannot change a reference's `finding`, `session` or `path`. Any decision, including a rejection, prevents ingest from replacing `refs.jsonl`. A [corrected path](../how-to/map-findings-to-code.md#4-review-the-references) requires a separate working copy with the same session ID.

A reference starts as `proposed`. The last decision for that reference in file order wins. `testimony map code -render` lists every reference for a finding with its current status, including those awaiting review.

## Session exports

The browser offers a Markdown report and a complete ZIP. File names use
`testimony`, the application name where possible, a UTC date when the
start time is known, a short folder identifier and either `-report.md`
or `-session.zip`. The preview lists the files in the ZIP before download.

A saved recording supports both formats before transcription. Without
`timeline.jsonl`, the browser report gives the session details and links
to the available files. It marks the timeline as unavailable and omits
duration, counts and findings. An unreadable or invalid timeline causes
an error.

The ZIP contains a freshly rendered `report.md` and the recognised session
files listed above, including both video formats when present. It includes
raw captures and the full review history. It excludes unrelated and
temporary files. A symbolic link or non-regular file in place of an
archive input prevents a complete export. The separate report may still
be available. If the session changes between preview and download, the
ZIP requires a fresh preview.

Export leaves the session folder and any saved report unchanged.
**The ZIP is unencrypted.** Browser filters do not limit its contents.

## `report.md`

`testimony report` writes a Markdown report from the saved timeline.
Browser downloads use the same format, with a shorter
[recording-only report](#session-exports) when the timeline is absent.
Links to `transcript.jsonl`, `audio.wav`, `screen.mp4` and `screen.webm`
are relative to the report and appear when the corresponding files exist.

### Session details

The header gives the session ID, application, participant, duration,
utterance and event counts, and any tasks. Duration is the latest speech
end or event time. Times appear as `MM:SS` with a leading minus sign for
times before the session start, except when they round to `00:00`.

### Timeline

Each utterance shows its start time, speaker and text. An event appears
under the first utterance whose time span includes it after extending
both ends by the join window. The default window is 2.5 seconds.
Unmatched events appear separately in time order. Event details can
include a selector, label, field value and route.

### Findings

The section opens with the [declared provenance](#findingsjsonl). Findings
are grouped by status in the order **Confirmed**, **Unverified**,
**Duplicate**, **Rejected**. Each group has a count. Each entry includes
its ID, type, severity, time, quotation, interface details or evidence
IDs, and any verdict and date.

If `findings.jsonl` is absent, the report points to `analyze` and `review`.
If it is unreadable, the report gives a short notice without the underlying
error. In both cases `testimony report` can still succeed.
