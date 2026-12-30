# Reliability review, 27 December 2026

This register covers the second review pass on the worktree based on `d48237e`.
Each entry pairs a reproducible failure with the regression check for its fix.
High priority means a risk of losing evidence or recording a decision the
reviewer cannot verify. Medium priority means misleading output, incorrect
timing or a blocked command.

## High priority

| Failure and evidence | Behaviour under test | Regression check |
| --- | --- | --- |
| A failed re-ingest truncates an earlier answer. A file-size limit reduces a 549-byte findings file to zero bytes. A failed first ingest leaves an empty file. | Findings, test drafts and references publish only after a complete staged write. The existing 549 bytes survive unchanged. A failed initial write leaves no output. | `TestCommitRecordsKeepsPriorFileOnWriteError` |
| A reader can see two revisions of one answer. A waiting writer can check an obsolete file after replacement and append to the wrong copy. | An open reader retains its snapshot. Both writers check the locked file against the current path before inspecting decisions. | `TestCommitRecordsPreservesOpenReaderSnapshot`, `TestRecordWritersReopenAfterWaitingForReplacement` |
| An unreadable prompt or an input error partway through an answer can still produce a verdict, test decision or reference decision. | Review stops before saving a response to a failed prompt. Normal end of input remains a clean exit. | `TestReviewDoesNotActOnFailedPrompts`, `TestReviewDistinguishesEOFAndReadFailure` |
| A failed confirmation obscures whether a decision is saved. An unchanged edit can announce acceptance before an append fails. | Confirmation follows the append. An output error identifies the saved decision without asking the reviewer to submit it again. | `TestReviewReportsSavedDecisionWhenConfirmationFails`, `TestUnchangedEditDoesNotClaimSuccessBeforeAppend` |
| Repeated fields or a null alongside a valid change silently discard part of a submitted edit. | The entire edit fails and the existing decision history remains intact. | `TestEditRejectsNullAlongsideValidChanges`, `TestEditRejectsRepeatedFields` |
| Repeated answer arrays, rubric declarations, record IDs or nested selectors can erase earlier values. Empty and null rubrics pass as omitted versions. | All three ingest commands refuse ambiguous answers before replacing prior data. A rubric remains optional. | `TestIngestRefusesAmbiguousAnswer`, `TestIngestRefusesRepeatedRecordFields` |
| A missing output value in `draft-tests -out -render` creates a file called `-render` containing the wrong document. | A recognised flag in place of a value produces exit 2. Explicit `-out=-render` still names a literal file. | `TestMissingValueDoesNotConsumeAnotherFlag` |

## Medium priority

| Failure and evidence | Behaviour under test | Regression check |
| --- | --- | --- |
| An unterminated final line of exactly 4 MiB loads but blocks replacement in all three ingest commands. | The decision guard accepts this line and checks for human records even beyond the normal total read limit, so an oversized machine answer remains recoverable. | `TestReingestAtUnterminatedLineLimit`, `TestGuardChecksDecisionsPastNormalReadLimit` |
| A 5.45 ms offset becomes roughly 5 ms. A 1.005 s speech timestamp rounds down to 1.00 s. | Offset calculation subtracts timestamps before converting to seconds. The transcript rounds decimal ties consistently. | `TestDerivedOffsetRetainsFractionalSeconds`, `TestMapSegmentsRoundsDecimalTies` |
| A click at 0.1 s falls outside a 2.5 s window centred on speech starting at 2.6 s. Test drafting and mapping lose similar boundary events. | Inclusive window bounds use exact microsecond arithmetic for representable times and preserve finer inputs. | `TestRenderJoinsDefaultWindowBoundary`, `TestEventsNearDecimalBoundaries`, `TestWindowsIncludesDecimalEndpoints` |
| A word with a missing or null time appears at zero during merge. | Merge retains the utterance and genuine zero timestamps, omitting unusable alignments. | `TestMergeOmitsUnalignedWords` |
| A relative home directory scatters capture folders across projects. An address without `-demo` is ignored. Empty engine arguments reach transcription. | The CLI reports a usage error before creating a session or invoking an engine. An explicit output root remains valid. | `TestCaptureRejectsUnusableDefaults`, `TestTranscribeRefusesBlankEngineArguments` |
| A subcommand help or flag error exits the calling process. | The dispatcher returns the requested status and prints one usage block. | `TestRunReturnsFlagStatus` |
| Installation guidance fails after changing directory or when another executable appears earlier on PATH. Missing home or package manager settings give unusable instructions. | Offline fixtures execute the printed PATH command in a new shell. They cover relative directories, spaces, apostrophes, an earlier installation and an explicit destination without a home directory. | `.github/tests/installer.sh` |

## Verification scope

The local checks cover ordinary and race-enabled Go tests, the source-built
CLI, synthetic recordings, a real file-size limit in a child process, offline
installer fixtures and archive checks for macOS and Linux on AMD64 and ARM64.
The native installation test runs on macOS ARM64. Speech and timing fixtures
substitute for live hardware and engines. Hosted signing and publication are
outside the local checks.
