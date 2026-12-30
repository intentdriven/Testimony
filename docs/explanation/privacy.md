# Privacy

Testimony stores a session on the computer where you run it. A recording
can identify a participant by voice, show personal messages on screen or
reveal what someone types. Even a report with no recording attached can
contain enough detail to identify them.

## The privacy boundary

The [local interface](../how-to/use-the-local-interface.md) connects your
browser to a process on the same computer. It serves the interface and the
selected session library over a local connection. Saving a recording sends
it from the tab to that process. Closing the tab leaves the server running
until you stop it with Ctrl+C in the terminal.

The private link in the terminal unlocks the library for this run. Anyone
on this computer with the full link can open it, so keep it out of shared
logs, screenshots, and messages. The automatic browser launch uses a
separate one-use link. The tab removes the link from the address bar and
keeps access in tab storage when available. A recording or download link
grants access to that file only. Stopping the server ends access through
these links. Files you download remain on disk.

Testimony creates new library and session folders with owner-only
permissions. Existing folders keep their permissions. Check who can read
them on a shared computer. Backups and synchronisation software can copy
files from both the library and the browser’s downloads folder.

The sample contains a synthetic voice reading the supplied transcript
and a screen recording of the settings demo. Playing it needs no microphone,
screen sharing, speech model or network access.

## What a recording contains

- **Browser capture** records the microphone. Video is optional. Each
  recording with video requires a fresh selection of a tab or window.
  Everything visible there can appear in the video, including notifications.
  The browser records no system sound. Replay plays the saved files
  without repeating the participant’s actions.
- **Command-line capture** with `record` uses the microphone on macOS.
  The optional `-video` flag captures the screen. The demo can also record
  clicks and input values. The clicks-only command depends on the
  [installed version](../how-to/install.md). On v0.4.0, `testimony demo`
  captures clicks alone. Asking that release for help with `record clicks`
  can start the microphone.
- **Demo capture** stores interaction details such as labels, routes and
  field values. The demo page also requests the rrweb recorder from a
  public content delivery network. That service can see connection details
  such as the browser’s IP address and the time of the request. The browser
  checks the script against a pinned hash. If the script is unavailable or
  fails the check, clicks still appear in `interactions.jsonl`. The separate
  replay archive stays empty. When present, that archive can include page
  contents and changes that never appear in the timeline.
- **Terminal capture** can include file paths, account names, private
  messages and credentials printed by a command. `import` uses output
  events for the timeline. Commands echoed by the shell are output too.
  The original `terminal.cast` retains all events, including keystrokes if
  input capture is enabled. See [Record a terminal session](../how-to/record-a-terminal-session.md).

## Speech and analysis

Speech recognition runs locally. The browser interface uses an installed
engine and model. Its setup guide provides commands to copy and run in a
terminal. Installing tools and downloading models require network access.
A command-line speech engine can also fetch model files on first use.
These downloads do not require sending the recording to the publisher.

Analysis is a separate choice. `analyze` and **Analysis request** prepare
text for a model you choose. A request can contain exact quotes, tasks,
input values and terminal output. Requests for test drafts and source
locations also contain evidence. A `map code` request includes the absolute
path to the application’s repository. None of these commands sends the
request to a model. Anyone you give the request to can read its contents,
including a cloud service if you paste it there.

The [local analysis guide](../how-to/analyse-locally.md) keeps the request
on the same computer. The `-backend local` flag on `analyze -ingest` records
your declaration about where the answer comes from. It cannot verify or
control that choice. The browser records `unrecorded` and leaves the model
name out. The [findings file](../reference/session-directory.md#findingsjsonl)
and the report carry this information.

## Reports and exports

A Markdown report can include tasks, quotes, field values, terminal output
and review decisions. It links to the transcript and recordings. Sending
the report alone shares its text without attaching the linked files.

A [complete session ZIP](../reference/session-directory.md#session-exports)
is **unencrypted**. It includes the recordings, raw captures and review
history when present. Hiding an event with a filter or rejecting a finding
leaves the underlying evidence in the archive. A downloaded copy, a still
image or a replay clip needs the same care as the original.

## Participant pseudonyms

A participant ID such as `P1` lets you keep the link to a real name separate
from the session. The transcript’s speaker label can also be `P1` simply
because the speech engine supplies no speaker name. Neither label removes
identifying details from speech, the screen or typed text.

## Consent

Informed consent covers what you record, who can see or hear it, how you
transcribe and analyse it, and how long you keep each copy. A participant
who agrees to local recording may have different expectations about cloud
analysis or sharing a ZIP. Agree those uses before recording. A retention
period needs to cover downloads, backups and derived files as well as the
original session.
