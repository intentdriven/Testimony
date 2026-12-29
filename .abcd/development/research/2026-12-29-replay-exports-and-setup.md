# Setup, replay and export checks, 29 December 2026

## What the operator can verify

In an empty library, **Explore a sample session** opens a private copy of the example. The sentence at 00:22 leads to **Replay clip** and a second **Save** click at 00:24.100. **Watch screen** plays from the current position. **Play** follows the audio and timeline. The welcome screen is the only place in the browser that offers to create a sample. Existing copies keep their own evidence, including copies without recordings.

The speaker and camera indicate the available tracks. Without working sound, **Silent replay** appears alongside the track icons. The accessible play control is labelled **Play silent timeline**. Each unavailable track has a crossed icon. An invalid audio offset or unreadable WAV leaves the screen recording available. The green **On this computer** label sits beside the session date. It describes storage on the machine running the local library. An exported copy can still leave that machine.

## Review coverage

The four reviews use the local changes against `d48237e`, including the files absent from that commit. They cover 17 acceptance criteria and seven scope conditions. The evidence check verifies 398 source line references against the reviewed files.

| Intent | Design and tests | Criteria met |
| --- | --- | ---: |
| [Speech setup and workspace controls](../intents/shipped/itd-2612291337481837-alice-sets-up-local-transcription-from-a.md) | [Specification](../specs/closed/spc-2612291338213868-alice-sets-up-local-transcription-from-a.md) | 5/5 |
| [Nearby actions and local video](../intents/shipped/itd-2612291347570955-alice-selects-a-sentence-sees-nearby.md) | [Specification](../specs/closed/spc-2612291347588394-alice-selects-a-sentence-sees-nearby.md) | 4/4 |
| [Report and complete session](../intents/shipped/itd-2612291348207288-alice-can-identify-an-exported-study-by.md) | [Specification](../specs/closed/spc-2612291348204785-alice-can-identify-an-exported-study-by.md) | 4/4 |
| [Narrated offline sample](../intents/shipped/itd-2612291521091125-alice-tries-testimony-offline-hears-the.md) | [Specification](../specs/closed/spc-2612291521498808-alice-tries-testimony-offline-hears-the.md) | 4/4 |

The v0.19.2 register contains 317 issues, 313 resolved, and 53 decisions. Counts include regressions in intermediate builds. The strict issue check finds no drift in 348 records. There are 25 shipped intents, five planned intents, 26 closed specifications, and five open ones.

## Evidence and boundaries

- **Speech setup.** The [guide](../../../internal/webui/assets/setup.js) shows missing components and a fixed command for each step on macOS. Copying text does not execute it. The model command checks the download against a fixed SHA-256 digest and refuses an existing destination. Rechecking the local engine and model preserves the recording. Cancelling or changing the active engine invalidates pending checks.
- **Local capture.** The [replay decision](../decisions/adrs/2612291434316376-use-a-local-recording-for-visual-replay.md) keeps the chosen view as video after explicit permission. The player seeks through saved frames without running the mock or sending commands to a terminal. A selected sentence shows nearby events, including terminal output. Jump locates the original event even with a filter or equal timestamps. The [terminal display check](../../work/issues/resolved/iss-2609120520334220-imported-terminal-output-keeps-ansi-csi-sequences-raw-report.md) covers reports, model requests and the browser. Removing display formatting leaves the original cast, interaction records and timeline intact.
- **Exports.** The operator can choose a Markdown report or the complete ZIP before or after transcription. The report uses relative links. An early summary names the session and recordings and marks the missing timeline. Both the preflight and the download check the [chosen report type](../../work/issues/resolved/iss-2612291558120602-a-timeline-report-can-become-a-recording.md). A change in either direction returns a conflict when only the other format is available. The check binds the type of report. A later review of the same timeline can still appear in a fresh report.
- **ZIP contents.** The operator sees the recognised file names and a warning about private captures before download. The server checks the chosen inventory again after rendering the report. The [archive tests](../../../internal/webui/export_test.go) cover unsafe files, stale choices, concurrent review and interruption. An unexpected change to a streaming recording aborts the transfer. This is not a filesystem snapshot. An outside editor that changes and restores both data and metadata between checks can escape detection.

## Local measurements

The [sample media](../../../examples/sample-media/) contain 82 seconds of synthetic mono speech and a silent 896 × 800 VP8 screen recording of the existing settings example. The two files total 3,527,656 bytes. The [production sample](../../../internal/sample/) copies the media into a new session. The binary needs no synthesiser, network, microphone, screen permission or speech model for this path.

All ten measured speech onsets fall 8 to 14 ms after their transcript starts. The estimated true peak is −1.49 dBTP with no clipped samples. A second transcription yields the same word count with two spelling differences. The screen check decodes 1,111 frames. All 25 forward and backward seeks show the expected state, including the ten logged event times. One real-time headless playback takes 82.026 seconds and reports 39 dropped presentation frames. All ten action frames appear at their intended times.

The following observations come from local synthetic fixtures. Timings describe these runs only.

| Check | Observation |
| --- | --- |
| One decision in a 500-finding session with 20,000 extra events | Rebuilt finding cards fall from 500 to one. Created elements fall from 5,507 to 18. |
| Sidebar change at 1,440 × 900 on the same fixture | Canvas rectangle calls fall from 480,240 to 878. The observation windows are 632 and 633 ms. |
| Twelve successive search edits | 43 ms and 32 ms in the two runs. |
| Cold recording start | Waiting for the audio clock reduces the measured gap between a marker and the accompanying click from 401 ms to 20 ms. A separate run with a forced 420 ms delay measures a 6 ms gap. A clock that never advances releases both streams and permits a retry without saving a session. |
| Local tiny English model with 7.39 seconds of synthetic speech | The transcription request takes 251 ms in isolation and 241 and 243 ms in two concurrent profiles. The development binary takes 241 ms and the installed archive takes 289 ms for the same request. |

## Tutorial and terminal checks

- A new [sample](../../../internal/sample/) contains an 82-second recording. The 12-second landing-page clip matches its audio between 00:16 and 00:28. At 00:22 the local English recogniser hears “Hmm, I clicked save and nothing happened.” The change affects less than half a second of speech. The standalone recogniser run yields 15 utterances from the full recording, which merge with ten events. The bundled transcript uses ten authored segments.
- In an empty library, an independent browser opens the narrated sample, selects the first bug, and plays the clip through 00:22. Both downloads succeed. The ten items in the ZIP match the standalone report and the nine session files byte for byte.
- A fresh click-only session with external requests blocked records five events, including two Save clicks, and no audio or screen recording. Merging these events produces a report with both clicks.
- The [terminal](../../../internal/cli/terminal.go) shows five columns of faders in three rows for start and open, with one line for help and status. Pseudo-terminal checks cover colour, monochrome, plain ASCII, an unset locale, and guided finding review. Back leaves F-002 pending. Saving a confirmation reduces the pending count from two to one.
- The installer fixtures pass in sh, bash, and dash. Native installation uses a locally built Mac Arm archive. Build checks cover both architectures on macOS and Linux. The remaining three target binaries have no execution result in this check.

## Integration and remaining limits

The [browser checks](../../../internal/webui/testdata/browser/checks.js) pass in 19 Firefox profiles, including compact layouts, damaged sound and cancelled operations. The installed binary serves all 13 embedded resources. Removing and restoring the timeline between requests yields four HTTP 409 responses with no attachment across the two choices and both request methods. Three downloaded reports match the CLI byte for byte. Complete exports contain 10, three, four and eight files across a sample, two untranscribed recordings and a transcribed study. Each entry matches its source or the freshly rendered report.

A clean source copy builds without the development records. Installer fixtures pass in sh, bash and dash. Both macOS and Linux archives build for arm64 and amd64 and match their checksums. The macOS arm64 archive also passes native installation and an isolated offline sample with no helper commands. CLI comparisons cover 88 identical merges, 22 matching refusals with preserved timelines, 88 unchanged re-imports and 432 byte-identical reports.

The [three timing observations](2026-12-29-installation-and-playback.md) remain open. These measurements cannot explain earlier timeouts with missing phase data. The [visual comparison](2026-12-29-waveform-screening.md) records a separate open question about the logo. These checks exclude real participants, physical recording devices, Safari, mobile hardware, hosted workflows, signing and publication.
