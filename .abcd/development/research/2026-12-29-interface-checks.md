# Browser interface checks, 29 December 2026

The [replay, export and setup checks](2026-12-29-replay-exports-and-setup.md)
cover the narrated sample, welcome-only invitation and current register.

## Scope and outcome

The [interface intent](../intents/shipped/itd-2612290948225168-alice-opens-testimony-on-this-computer.md) has four met criteria and two surviving scope conditions. The [specification](../specs/closed/spc-2612290949110170-alice-opens-testimony-on-this-computer.md) covers the embedded browser application on the same computer. The [layout decision](../../work/decisions/dcn-2612290955035301-a-first-visit-uses-an-original-waveform.md) pairs an original waveform and a quotation from the sample with an uncluttered first visit. The waveform is illustrative. The silent sample contains no audio. The marks in the session player use the saved times of utterances and interactions.

This pass accounts for 27 further resolutions after the [installation and playback checks](2026-12-29-installation-and-playback.md). These comprise 15 bugs, three performance issues and nine usability issues, including defects caught in intermediate layouts. The two major findings concern recording recovery and unreadable controls. Across the three passes beginning with the [session reliability review](2026-12-28-session-reliability.md), 103 resolutions include 61 bugs, 27 performance issues and 15 usability issues.

The v0.19.2 register contains 265 issues, 261 resolved, plus 35 structured decisions. The strict issue drift check reports no findings across 292 records. All 21 shipped intents have reviews. Five planned intents pass readiness. There are 22 closed specifications and five open ones. These are local records. No release or publication is part of the check.

## Evidence by task

The [browser suite](../../../internal/webui/testdata/browser/browser_test.go) exercises the embedded page using disposable profiles, a synthetic microphone and a local test recogniser. Its [interaction checks](../../../internal/webui/testdata/browser/checks.js) cover eight profiles with widths from 320 to 1,440 CSS pixels.

| Task | Check |
| --- | --- |
| Start offline | A preview and appearance changes leave the library empty. Both sample buttons share a [pending request](../../work/issues/resolved/iss-2612291026062568-the-welcome-screen-and-drawer-accept.md). A [new copy](../../work/issues/resolved/iss-2612290946393181-a-library-refresh-can-list-a-new-offline.md) appears in the library only after its timeline and report are complete. The [sample description](../../work/issues/resolved/iss-2612291018591272-the-initial-sample-button-label.md) includes the time, quote and silent replay. |
| Read at a comfortable size | A [320-pixel window](../../work/issues/resolved/iss-2612290949426243-on-a-320-pixel-display-the-first-session.md) contains the welcome screen within its width, including at a [32-pixel default font size](../../work/issues/resolved/iss-2612290949428336-the-interface-fixes-the-root-to-14.md). [Touch targets](../../work/issues/resolved/iss-2612290949428201-the-transcript-and-interactions.md) measure at least 44 pixels per side in the checked views. The transcript disclosure measures 19 pixels in the baseline. |
| Choose an appearance | [Appearance storage](../../work/decisions/dcn-2612291030065835-only-the-explicit-display-choice-enters.md) records only an explicit light or dark preference at the local browser address. Two storage-disabled profiles still switch modes and open the sample. Nine controls meet the 4.5 to 1 floor with [forced colours](../../work/issues/resolved/iss-2612291018497846-forced-colours-combined-with-a-dark.md) and a dark system preference. |
| Open a session | The drawer closes on Escape, has a [single visible close control](../../work/issues/resolved/iss-2612291019003928-opening-the-session-drawer-prints-a.md) and [returns focus](../../work/issues/resolved/iss-2612291018577237-choosing-a-session-from-the-narrow.md). The [search action](../../work/issues/resolved/iss-2612291018588210-in-the-first-layout-pass-the-search-icon.md) stays with the timeline filters at 901 pixels. An [audio timing warning](../../work/issues/resolved/iss-2612291019012113-an-audio-timing-warning-beside-export.md) leaves room for the title and export at 711 pixels. |
| Record and import | Two quick activations open [one capture sheet](../../work/issues/resolved/iss-2612290941485010-two-quick-presses-of-record-open-two.md). [Long filenames](../../work/issues/resolved/iss-2612291018525565-the-standard-file-control-shortens-a.md) wrap. [Import errors](../../work/issues/resolved/iss-2612291018501270-in-the-first-layout-pass-import.md) stay visible. Form fields [hold their values](../../work/issues/resolved/iss-2612290941496504-during-decoding-or-saving-the-form.md) while saving. After a simulated disconnect the [keyboard reaches](../../work/issues/resolved/iss-2612291018545980-stopping-a-recording-removes-the-active.md) the [recovery download](../../work/issues/resolved/iss-2612290949426742-after-a-recording-fails-to-save-at-390.md). The WAV matches the recording after retry byte for byte. |
| Check a quotation | The first sample finding highlights the quote at `00:22` among its neighbouring clicks. [Event labels](../../work/issues/resolved/iss-2612290943456840-an-event-in-the-timeline-runs-the-action.md) separate the action, field and value. [Finding names](../../work/issues/resolved/iss-2612291026078818-session-buttons-announce-only-the.md) include time, type, severity, status and any duplicate target. A narrow window switches between the timeline and the selected finding. |
| Keep a place | A [manual page change](../../work/issues/resolved/iss-2612290943460022-moving-to-the-next-or-previous.md) focuses the first visible row. [Successful creation and merging](../../work/issues/resolved/iss-2612291026069318-opening-the-workspace-from-a-keyboard.md) leave an available keyboard control. A [delayed failure](../../work/issues/resolved/iss-2612291026071893-when-a-sample-creation-or-timeline-build.md) restores the retry action. An [interrupted transcription](../../work/issues/resolved/iss-2612291018590313-starting-transcription-in-the-combined.md) keeps the existing export link. |

The [timestamp baseline](../../work/issues/resolved/iss-2612290949428489-timeline-timestamps-in-the-light.md) measures 4.25 to 1 on white. In a sample workspace at 1,366 × 860, the lowest measured ratio across 21 text and background pairs is 6.27 to 1 in light and 6.66 to 1 in dark. These checks use computed text colours and composite the backing layers. They do not measure the decorative gradient. The reduced-motion profile exercises the same controls with transitions off.

## Local measurements

| Operation | Baseline | Current |
| --- | ---: | ---: |
| Median time for [one selection](../../work/issues/resolved/iss-2612290939433759-expanding-one-finding-replaces-the.md) among 500 findings | 13 ms | 2 ms |
| Replacement cards on each selection | 500 | 0 |
| [Duplicate options](../../work/issues/resolved/iss-2612290939440660-opening-a-finding-prepares-every.md) built before opening the picker | 500 | 0 |
| [Session response](../../work/issues/resolved/iss-2612291018236798-opening-the-session-sends-the-player.md) for 30,000 utterances with eight word timings each | 9,978,079 bytes | 3,855,855 bytes |
| Median handler time for the same response | 192 ms | 134 ms |
| Median bytes allocated in the handler | 195,744,480 | 134,100,808 |
| Median process peak resident memory | 205,291,520 bytes | 149,438,464 bytes |

The selection measurement covers seven successive activations and forced layout in a 1,440 × 900 window. It excludes painting and network time. Opening the duplicate picker builds 499 eligible IDs and one placeholder. The response comparison uses five alternating pairs of fresh processes and an in-memory request to the same handler. Local timing varies. Two event-only control sets of 60,000 and 155,000 rows retain their response sizes. The [player projection](../../work/decisions/dcn-2612291030054292-the-session-view-sends-utterance-spans.md) leaves the saved timeline and analysis input intact. [TestBrowserTimelineLeavesWordAlignmentInEvidence](../../../internal/webui/library_test.go) checks both.

## Integration and limits

Go 1.25.11, 1.26.10 and 1.27.5 pass vet and all 800 top-level tests in 16 packages with no skips. Go 1.26.10 also passes the race, shuffled and alternate JSON checks. Statement coverage is 92.6 per cent. The production command serves all eight embedded resources. The sample, reviewed sample and transcribed session produce the same Markdown through both interfaces.

The parallel local speech trial uses 7.39 seconds of synthetic audio and a tiny English model. Speech appears after 356 ms on desktop and 348 ms in the compact window, measured from the start of the browser check. Both place speech at 5.0 seconds and the click at 5.3 seconds. Playback advances from that selection within 1,081 ms and 811 ms respectively on the same clock. The timelines match each other. Each downloaded report matches its own command-line rendering.

From an isolated checkout, `go install ./cmd/testimony` places the command in an empty temporary home. With only that command on the search path, the sample contains 20 timeline entries and five findings. The interface serves the seven assets byte for byte from the executable. The report download matches a fresh command-line rendering. The check also covers import, merge, drafting and mapping from a separate clean build.

The installer passes under sh, bash and dash. All four macOS and Linux archives pass their checksum checks. Native installation covers macOS arm64 only. A helper-free environment opens the offline sample. The comparison includes 88 matching merges, 22 refusals preserving the timeline, 88 unchanged re-imports and 432 identical report pairs. The read-only status check advises a manual merge for new evidence.

The [four open observations](2026-12-29-installation-and-playback.md#verification-and-open-observations) retain their original limits. A separate Chromium-based layout check starts its process in 1 ms but receives no local page request within 50 seconds. The browser reports display-link errors. Their role in the timeout is unconfirmed. A local measurement script also checks the contrast result before collecting it on one run. Correcting that script gives a complete measurement without changing the application. No physical microphone, mobile hardware, Safari, full WhisperX environment or release signing is part of this check.
