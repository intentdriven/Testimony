# Installation, playback and library checks, 29 December 2026

## Scope

The working tree uses `d48237e` as its base. The [28 December review](2026-12-28-session-reliability.md) accounts for 54 resolutions. This follow-up adds 22, including regressions in intermediate builds. The combined pass covers 46 bugs, 24 performance issues and six usability issues. Twelve carry major severity. The count includes test and installer defects.

At this checkpoint the local register contains 238 issues, 234 resolved, plus 32 structured decisions. The strict audit checks 264 records and finds no issue drift. All 20 shipped intents have review receipts. All five planned intents pass readiness. There are 21 closed specs and five open specs. Repository setup, capture and validation use v0.19.2 for this pass. The separate command on the default shell path reports v0.19.3.

The [browser interface checks](2026-12-29-interface-checks.md) give the wider set of browser fixtures, measurements and register totals.

## Installer

The [installation decision](../../work/decisions/dcn-2612290920160407-the-installer-reserves-private-space-for.md) keeps the executable on the destination filesystem for verification and final replacement. Every test uses temporary files. The real installation and shell profiles stay untouched.

- The [cleanup fixture](../../../.github/tests/installer.sh) records removal requests without deleting the supplied markers. It catches [unrelated paths inherited from the calling shell](../../work/issues/resolved/iss-2612290916392405-installer-cleanup-can-include-unrelated.md). A failed release check requests removal of the private download directory alone. In sh, bash and dash, interruption during [private staging](../../work/issues/resolved/iss-2612290916402175-the-release-installer-stages-a-binary-at.md) returns 130, removes both temporary directories and preserves the previous command.
- [Required tools](../../work/issues/resolved/iss-2612290916403572-a-minimal-shell-missing-mktemp-tr-or.md) and [temporary storage](../../work/issues/resolved/iss-2612290916410614-an-unusable-temporary-directory-ends.md) receive separate checks. Missing commands, an unavailable directory and a two-line installation path exercise the diagnostic paths before download.
- A custom destination and a home name containing a space and an apostrophe test [local tool discovery](../../work/issues/resolved/iss-2612290912374950-a-custom-installation-directory-hides-an.md). A new shell in a different directory resolves the selected command and helpers, including when the first search uses [relative directories](../../work/issues/resolved/iss-2612290919050352-a-relative-search-path-finds-the-media.md). The [timestamp reader](../../work/issues/resolved/iss-2612290913330911-an-existing-ffmpeg-executable-ends-the.md) can live apart from the converter and speech engine. Both local platform fixtures [keep a working reader](../../work/issues/resolved/iss-2612290919048016-local-ffmpeg-installation-replaces-a.md) while adding the converter.

## Playback

The [playback decision](../../work/decisions/dcn-2612290907274930-playback-waits-for-recording-metadata.md) gives the recording control of the playhead during audible intervals. The display clock covers the surrounding silence. These changes affect playback only. The session files retain their original timestamps.

| Condition | Observed behaviour |
| --- | --- |
| [Browser withholds drawing callbacks](../../work/issues/resolved/iss-2612290853077064-when-the-browser-defers-animation-frames.md) | The independent 1.2-second synthetic recording reaches its end while the original slider stays at zero for 6,032 ms. With media progress enabled, the slider reaches 1.2 and the control returns to Play recording at 1,846 ms with zero frames. |
| [Transcript precedes audio](../../work/issues/resolved/iss-2612290853081968-starting-playback-while-the-transcript.md) | A 250 ms display step leaves the selected time unchanged. Pausing before the recording loads cancels the request to play. |
| [First frame arrives 750 ms late](../../work/issues/resolved/iss-2612290856439169-a-delayed-frame-before-a-recording-with.md) | A half-second clip with a 0.1-second lead-in starts at 0.1 and ends at 0.6. A second Play restarts the session. |
| [Selection at the last event](../../work/issues/resolved/iss-2612290857537402-playing-the-last-visible-event-while-its.md) | The reviewer selects 0.3 seconds. Playback starts at 0.2 in the recording with a 0.1-second offset. This holds even on the [first duration notification](../../work/issues/resolved/iss-2612290901405533-the-first-duration-notification-can-make.md). |
| [Seek after Play while loading](../../work/issues/resolved/iss-2612290901396245-dragging-to-the-end-while-play-waits-for.md) | A later seek to the end of the 224.5-second transcript stops there. |
| [End of sound inside a longer timeline](../../work/issues/resolved/iss-2612290902594139-subtracting-a-0-2-second-offset-at-the.md) | For a half-second clip, the player requests no media seek at 0.7 seconds with a 0.2 offset, 0.57 with a 0.07 offset or 0.15 with a −0.35 offset. |

The [signed boundary comparison](../../work/issues/resolved/iss-2612290905595361-adding-the-offset-and-duration-can-put.md) allows for addition error below a single sample. An arithmetic cross-check covers 432,018 combinations of duration and signed millisecond offsets. Each exact end falls outside the playable interval and each preceding 16 kHz sample stays inside.

## Library performance

The [library decision](../../work/decisions/dcn-2612290930029816-the-browser-keeps-library-buttons-and.md) keeps the same row for the same ID, application, participant and start time. Each timing is the median of five measurements in a disposable Firefox profile with 1,500 synthetic studies at 1,024 × 768. Search timings cover the synchronous input handlers. Navigation and refresh run from the click to the workspace DOM change. These figures exclude painting.

| Action | Initial build | Final check |
| --- | ---: | ---: |
| [Open another session](../../work/issues/resolved/iss-2612290927164963-opening-a-session-rebuilds-every-library.md) | 30 ms | 1 ms |
| [Type a five-letter prefix that retains every study](../../work/issues/resolved/iss-2612290927179356-each-search-keystroke-formats-dates-and.md) | 132 ms | ≤ 1 ms |
| Narrow to 611, 111 and 11 results, then clear | 37 ms | 2 ms |
| [Refresh the unchanged library](../../work/issues/resolved/iss-2612290927188542-refreshing-an-unchanged-library-still.md) | 63 ms | 43 ms |

A search-only optimisation raises the median refresh time to 77 ms. Reusing unchanged summaries removes that regression. Five switches each add zero buttons and retain keyboard focus. Additional checks cover [a reordered neighbouring study](../../work/issues/resolved/iss-2612290929141150-a-library-refresh-that-reorders-a.md), updated participant search, and [a newer selection during sample creation](../../work/issues/resolved/iss-2612290929153636-creating-a-sample-with-a-filtered.md).

## Verification and open observations

Go 1.25.11, 1.26.10 and 1.27.5 each pass vet and all 798 top-level tests in 15 packages. No tests skip. The race detector, shuffle seed 20261229 and alternative JSON implementation pass on 1.26.10. Cross-package statement coverage is 92.5%. The final Firefox run passes at 1,440 × 900, 390 × 844, 320 × 640 and 1,024 × 768 in 14.19 seconds.

Two independent profiles use local whisper.cpp with the tiny English model and 7.39 seconds of synthetic speech. The desktop and compact profiles show speech after 305 and 285 ms respectively. Playback advances from the chosen event by 827 and 1,029 ms from the start of the browser check. The utterance starts at 5.0 seconds and the click lands at 5.3. Both merged timelines match, and each 395-byte report matches its CLI counterpart.

A clean source export exercises the sample, terminal import, merge, report, drafting and mapping. Installer fixtures pass under sh, bash and dash. The four macOS and Linux archives for arm64 and amd64 match their checksums. Only macOS arm64 receives a native installation test. The binary runs the sample offline under a temporary home with no helpers. The CLI comparison covers 88 matching merges, 22 matching refusals with preserved timelines, 88 unchanged re-imports and 432 byte-identical reports. The read-only status sequence in the [session review](2026-12-28-session-reliability.md) also passes.

These checks use no participant data. They exclude physical microphones, Safari, mobile hardware, a full WhisperX installation, hosted workflows, release signing and publication.

Three timing observations remain open. The [presentation checks](2026-12-29-replay-exports-and-setup.md) cover the separate terminal formatting issue.

- The [compact Firefox check](../../work/issues/open/iss-2612290903255138-the-390-844-firefox-check-misses-the.md) misses its six-second playback limit once. Two separate processes reach the 50-second limit. One has no sample yet. A [diagnostic fixture](../../work/issues/resolved/iss-2612290906000891-a-nonzero-headless-browser-exit-hides-a.md) preserves an assertion alongside a failing process exit. A simulated playback refusal reports frame, media and control state at the same six-second deadline.
- The [independent browser startup check](../../work/issues/open/iss-2612290919476560-an-independent-chromium-based-browser.md) records two 50-second timeouts before the first local page request, one with software rendering. Neither gives a playback verdict on the final build.
- The [parallel speech timing observation](../specs/open/spc-2612281541275722-local-speech-timing.md) lacks phase timings for the original five-second miss. Successful independent measurements cannot establish its cause.
