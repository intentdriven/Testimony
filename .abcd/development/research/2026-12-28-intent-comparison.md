# Planned outcomes and working behaviour, 28 December 2026

This comparison covers the Testimony working tree based on `d48237e`. The 12 retrospective plans account for 46 criteria. The first comparison finds 38 met, six qualified and two unmet. The working code meets 42 with four qualifications. The agreed [terminal design](../plans/2026-12-28-terminal-interface.md) adds five more criteria, all met.

## Method and scope

The baseline includes local work outside the base commit. Retrospective plans describe observable outcomes for that work. They cannot establish the order or motivation of earlier changes. The comparison records the initial result separately from evidence after corrections. The terminal plan precedes its implementation. Four further plans cover existing drafts.

A number in a result column is the position of the criterion in the linked intent. A qualification means the main behaviour is present with a limit on its use or on the available evidence. An absent feature has no implementation at the baseline. Each shipped intent carries the individual verdicts and evidence. The status `shipped` describes the local development record. This comparison makes no release or publication claim.

## Working changes

| Intent and implementation spec | Criteria | First comparison | Current comparison | Evidence and limits |
| --- | ---: | --- | --- | --- |
| [Offline sample](../intents/shipped/itd-2612281443293716-alice-runs-testimony-sample-on-a-machine.md) · [spec](../specs/closed/spc-2612281447591798-alice-runs-testimony-sample-on-a-machine.md) | 3 | All met | All met | Six embedded inputs create a fresh eight-file study. The CLI yields ten utterances, ten interactions and two rendered tests, one accepted and one edited. |
| [Installation and recovery](../intents/shipped/itd-2612281445248811-installing-testimony-gives-alice-a.md) · [spec](../specs/closed/spc-2612281448023186-installing-testimony-gives-alice-a.md) | 4 | 3, 4 met · 2 qualified · 1 unmet | All met | Preflight checks precede fetching. A version mismatch retains the previous executable and shows the source command. A shell trial covers paths with trailing newlines. |
| [CLI help and recovery](../intents/shipped/itd-2612281445272390-command-help-gives-alice-a-short-way-to.md) · [spec](../specs/closed/spc-2612281448034235-command-help-gives-alice-a-short-way-to.md) | 4 | 1, 2, 4 met · 3 qualified | 1, 2, 4 met · 3 qualified | Help uses the parser. Missing values and damaged manifests fail early. Commands quote the selected paths. Relative paths require the same working directory. A failed acknowledgement names the saved output. |
| [Recording and shutdown](../intents/shipped/itd-2612281445280911-alice-records-microphone-audio-or-tries.md) · [spec](../specs/closed/spc-2612281448036625-alice-records-microphone-audio-or-tries.md) | 4 | 3, 4 met · 1 qualified · 2 unmet | All met | A successful probe brackets the saved epoch. Both interrupt requests finish before either grace period starts. Browser replies leave the append lock available. First-sample timing remains unmeasured. |
| [Transcription and import](../intents/shipped/itd-2612281445280803-alice-retries-transcription-or-imports-a.md) · [spec](../specs/closed/spc-2612281448041220-alice-retries-transcription-or-imports-a.md) | 4 | 2, 3, 4 met · 1 qualified | 2, 3, 4 met · 1 qualified | Local model preflight covers whisper.cpp. WhisperX manages its own model. Staging, combined size checks and rollback cover returned errors. Recovery during a process interruption between renames remains unverified. |
| [Evidence timing](../intents/shipped/itd-2612281445293471-speech-clicks-and-terminal-output-follow.md) · [spec](../specs/closed/spc-2612281448055451-speech-clicks-and-terminal-output-follow.md) | 4 | All met | All met | Speech, terminal output, window endpoints, missing word times and signed display clocks agree across the pipeline and the review displays. |
| [Human decisions](../intents/shipped/itd-2612281445295177-reviewers-can-replace-an-unchecked.md) · [spec](../specs/closed/spc-2612281448053288-reviewers-can-replace-an-unchecked.md) | 5 | All met | All met | The three record families reject ambiguous inputs and check identity again when saving. A failed prompt writes nothing. A failed acknowledgement names the decision. |
| [Large sessions](../intents/shipped/itd-2612281445307644-alice-can-import-a-long-session-open-its.md) · [spec](../specs/closed/spc-2612281448064313-alice-can-import-a-long-session-open-its.md) | 3 | All met | All met | Stable ordering, indexed evidence windows and bounded publication reduce repeated work. The measured fixtures and denominators are in the resource review. |
| [Local library](../intents/shipped/itd-2612281446367122-the-testimony-ui-command-opens-a-local.md) · [spec](../specs/closed/spc-2612281448061205-the-testimony-ui-command-opens-a-local.md) | 4 | All met | All met | Opening, searching by participant, opening a filtered result and retrying an unavailable library have direct browser checks. Capture and first merge share the session lock. |
| [Browser audio](../intents/shipped/itd-2612281446377500-alice-records-narration-in-the-browser.md) · [spec](../specs/closed/spc-2612281448078386-alice-records-narration-in-the-browser.md) | 4 | All met | All met | The simulated microphone, recovery download, direct WAV import, offset and incomplete upload checks run against disposable studies. |
| [Local speech](../intents/planned/itd-2612281446379226-alice-selects-an-installed-speech-engine.md) · [spec](../specs/closed/spc-2612281448072828-alice-selects-an-installed-speech-engine.md) | 3 | 1, 3 met · 2 qualified | 1, 3 met · 2 qualified | Playback works without an engine. Local recognition retains clicks and offsets. Cancellation preserves the earlier files. A separate timing observation remains open. |
| [Playback and review](../intents/shipped/itd-2612281446379396-in-the-browser-alice-selects-a-finding.md) · [spec](../specs/closed/spc-2612281448080445-in-the-browser-alice-selects-a-finding.md) | 4 | 2, 3, 4 met · 1 qualified | 2, 3, 4 met · 1 qualified | Cited evidence survives ties and page changes. A stale second tab cannot revise a finding. Exports match the CLI. An empty answer still requires manual review. |
| [Terminal interface](../intents/shipped/itd-2612281446385526-a-compact-session-summary-shows-alice.md) · [spec](../specs/closed/spc-2612281448085519-a-compact-session-summary-shows-alice.md) | 5 | Absent | All met | Bare invocation offers a start or session view. Status shows the next queue. Numbered review asks before saving in all three queues. Redirected and plain output retain their conventions. |

The installation and recording corrections close the two unmet criteria. They also close qualifications on the version diagnostic and the start clock. The [first-run review](2026-12-27-first-run-review.md), [reliability review](2026-12-27-reliability-review.md), [resource review](2026-12-27-performance-review.md) and [browser measurements](2026-12-28-local-interface-checks.md) describe the specific cases, inputs and limits.

### Local speech

The implementation spec is closed. A separate [timing spec](../specs/open/spc-2612281541275722-local-speech-timing.md) keeps the intent planned. Its three functional criteria have the following evidence.

1. **Met.** `TestNoSpeechToolsRequiredToKeepAudio` reads the saved WAV without a recogniser. The narrow browser check displays the missing setup and allows opening the sample.
2. **Qualified.** `TestTranscribeAndMerge` retains speech at 0.1 s and an event at 0.4 s. A real local model preserves speech at 0.75 s and a click at 2.25 s. The [30-minute recording](2026-12-28-local-interface-checks.md#local-speech-trial) retains the last event at 1,799.8 s. One parallel fixture exceeds its overall five-second limit. Two instrumented parallel profiles show aligned playback after 424 ms and 356 ms, including recognition requests of 368 ms and 297 ms. The cause of the longer observation remains unknown.
3. **Met.** `TestStopTranscription` and `TestTranscriptionKeepsExistingEvidenceOnFailure` cover cancellation and failure. The long real-model cancellation leaves the audio and earlier timeline byte-identical.

## Existing shipped intents

Eight existing intents have receipts covering 34 criteria, 25 met and nine qualified. Six receipts are present in the base revision. Two retrospective reviews cover managed recording and analysis against their delivery diffs and the local working tree. The check column adds current observations alongside the recorded verdicts.

| Intent and spec | Recorded verdicts | Current check and limits |
| --- | --- | --- |
| [Managed recording](../intents/shipped/itd-1-record-command.md) · [spec](../specs/closed/spc-1-record-command.md) | 1 met · 2, 3 qualified | The manifest and bounded shutdown have direct checks. Non-empty media alone cannot establish playability or the instant of the first physical sample. |
| [Analysis and findings](../intents/shipped/itd-2-analysis-findings.md) · [spec](../specs/closed/spc-2-analysis-findings.md) | 2 met · 1, 3 qualified | The host supplies the answer. Valid findings start unverified. The empty-answer case and the absence of an explicit keyframe request marker remain qualifications. |
| [Codebase mapping](../intents/shipped/itd-3-codebase-mapping.md) · [spec](../specs/closed/spc-2609152218094570-codebase-mapping.md) | 1, 2, 4, 5 met · 3 qualified | A confirmed web finding with a selector or route can produce reviewed source references. The issue draft depends on its timeline and may have no interaction-derived steps. |
| [Analysis provenance](../intents/shipped/itd-8-local-analysis.md) · [spec](../specs/closed/spc-2609150759135349-local-analysis.md) | All met | The command records the declared backend and model. The declaration does not establish how the host produced its answer. |
| [Regression tests](../intents/shipped/itd-9-regression-test-drafting.md) · [spec](../specs/closed/spc-2609120417480624-regression-test-drafting.md) | 2, 3 met · 1 qualified | Only confirmed findings feed test drafting. The rubric requests grounded steps. Ingest checks their shape and evidence references but cannot prove semantic derivation. |
| [Session location](../intents/shipped/itd-10-fixed-session-location.md) · [spec](../specs/closed/spc-2609150752365788-fixed-session-location.md) | 1, 2 met · 3 qualified | A clean temporary home produces a new default session root and a complete sample. This supplements the historical default-root test coverage. |
| [Terminal import](../intents/shipped/itd-11-terminal-cast-import.md) · [spec](../specs/closed/spc-2609120417486971-terminal-cast-import.md) | 1, 2, 3, 4, 5, 6, 8 met · 7 qualified | The archive holds the original cast bytes. The decoded event stream uses Unicode strings. Terminal-to-source mapping has its own plan. |
| [Session inference](../intents/shipped/itd-12-session-dir-inference.md) · [spec](../specs/closed/spc-2609120417292267-session-dir-inference.md) | 2, 3 met · 1 qualified | A production trial exercises all nine current session consumers with no explicit directory. Inference applies only in the session itself. |

The [superseded capture draft](../intents/superseded/itd-6-terminal-capture.md) is outside the totals. The earlier mapping [plan](2026-12-28-mapping-snapshots/planning.md) and [specification](2026-12-28-mapping-snapshots/specification.md) preserve duplicate material for comparison. The shipped mapping record and closed spec carry the active identifiers.

## Plans with implementation gaps

These four plans account for 13 criteria. The table distinguishes existing parts of the pipeline from the complete outcomes each plan requires. No new capture, participant or mapping mode is implied by a plan.

| Intent and open spec | Criterion | What the code supports |
| --- | ---: | --- |
| [Terminal mapping](../intents/planned/itd-2609152113364815-testimony-maps-a-confirmed-terminal-session-finding-to-the-c.md) · [spec](../specs/open/spc-2612281448099510-testimony-maps-a-confirmed-terminal.md) | 1 | A terminal-only fixture with one confirmed finding and no web anchors exits `map` with status 1 and produces no request. Cast import alone does not supply terminal mapping. |
| Terminal mapping | 2 | Imported events have an output label. No terminal mapping proposal exists to check for an inferred command. |
| Terminal mapping | 3 | Web references have validation. No terminal proposal passes through an evidence or revision check. |
| [Reference studies](../intents/planned/itd-4-reference-capture.md) · [spec](../specs/open/spc-2612281448102120-reference-capture.md) | 1 | Mode B supplies a label. The preference fields for pattern, app, sentiment, rationale and keyframe are absent. |
| Reference studies | 2 | A timeline can contain speech alone. There is no frame extraction or pattern association at the utterance time. |
| Reference studies | 3 | The session library has no cross-session tag catalogue of patterns, frames and quotes. |
| [External participants](../intents/planned/itd-5-participant-ready.md) · [spec](../specs/open/spc-2612281448108656-participant-ready.md) | 1 | Capture has no required consent reference or missing-consent refusal. |
| External participants | 2 | The participant field accepts an operator-supplied pseudonym. The program cannot guarantee pseudonymisation or separation of an identity key. |
| External participants | 3 | No retention pass removes expired recordings while retaining derived evidence. |
| External participants | 4 | Supplied speaker labels survive display. The local path has no automatic assignment of participant and moderator roles. |
| [Native application studies](../intents/planned/itd-7-native-app-capture.md) · [spec](../specs/open/spc-2612281448118411-native-app-capture.md) | 1 | Met. `TestMergeTranscriptOnlyWithoutT0` and the command-line trial produce a transcript-only timeline and report without interactions. |
| Native application studies | 2 | The session contains no extracted frame at an ambiguous utterance. |
| Native application studies | 3 | Findings have no explicit keyframe evidence channel. |

A native application study concerns the application under observation. A [native Testimony client](2026-12-28-native-apple-feasibility.md) is a separate platform question.

## Record checks

The counts and checks below describe the first comparison. The [session reliability review](2026-12-28-session-reliability.md) gives the subsequent measurements and register totals.

At the first comparison the local register contains 20 shipped intents with review receipts, five planned intents, no drafts and one superseded draft. There are 21 closed specs and five open specs. The 160 issues comprise 11 existing entries, 142 captures and seven findings from the [consistency review](../../work/reviews/2026-12-28-consistency/00-summary.md). The corrections cover all seven findings. Of the 160 entries, 158 are resolved. [Parallel speech timing](../../work/issues/open/iss-2612281513055215-one-parallel-local-speech-trial-exceeds.md) and [terminal colour codes](../../work/issues/resolved/iss-2609120520334220-imported-terminal-output-keeps-ansi-csi-sequences-raw-report.md) remain open.

At the same point the [decision register](../../work/decisions/README.md) holds 21 structured decisions alongside the [earlier log](../../work/DECISIONS.md). The intent audit checks receipt coverage. The strict issue audit checks links between intents and issues. Readiness checks cover each of the five planned intents.

## Verification on macOS arm64

| Check | Observed result |
| --- | --- |
| Repository setup | Both CLI copies and the repository setup report v0.19.2. Detection lists zero required gaps. The strict drift check covers 186 records and reports no discrepancies. |
| Go checks | 759 top-level tests pass across 15 packages with zero skips on Go 1.25.11, 1.26.10 and 1.27.5. On 1.26.10 the race detector and alternative JSON implementation each pass the same tests. Formatting and vet pass. |
| Offline start | A source install under a temporary home creates a sample with an empty tool path. Back leaves the sample findings unchanged. Confirming one finding and quitting leaves one pending. |
| Session summary | A single run of `status` on the synthetic 60,000-entry timeline takes 0.06 s with 47,316,992 bytes maximum resident memory. This is one observation on this machine. |
| Media | `TestConvertAudioIntegration` uses temporary FFmpeg and ffprobe executables. A short local whisper.cpp run retains speech at 0.75 s and a click at 2.25 s. The CLI and browser reports match byte for byte in three comparisons. |
| Browser | The [browser checks](../brief/06-delivery/02-verification.md#local-interface-checks) pass at 1,440 × 900, 390 × 844 and 320 × 640 with a simulated microphone. The automated suite uses a recogniser fixture. The real-model trials are separate. |
| Distribution | Offline installer fixtures pass under sh, bash and dash. The four macOS and Linux packages for arm64 and amd64 build and match their generated checksums. The macOS arm64 archive passes the local install check. The other three receive compile and packaging checks only. |

All trials use synthetic sessions. Physical microphones, device suspension, Safari, mobile hardware, hosted checks, release signing and publication remain outside this verification.

## Terminal follow-up

Two further guided review cases have direct reproductions. In the first build of the guide, [partial confirmation](../../work/issues/resolved/iss-2612281559045700-guided-review-accepts-a-partial-final-y.md) at end of input can save a decision when a terminal closes before Enter. The same input leaves the record byte-identical in all three queues with the complete-line check. Ordinary review retains its final-answer convention. [Back from a draft preview](../../work/issues/resolved/iss-2612281559049016-backing-out-of-a-guided-draft-edit.md) shows the original title and steps before another choice. The [history assertion](../../work/issues/resolved/iss-2612281601012442-the-draft-back-regression-checks-only.md) rejects a deliberately injected extra write even when the last decision remains correct. The [decision](../../work/decisions/dcn-2612281600365888-only-a-submitted-line-confirms-a-guided.md) limits these changes to the guide.

## Standards

The independent implementation review identifies four items. One blocks acceptance. A valid transcript can gain enough bytes in its timeline wrapper to exceed the row limit. `TestStatusChecksMergedSize` reproduces the unusable merge suggestion. Status and merge share the size check. The other items cover colour suppression on a real terminal, help for implicit session selection and US spelling in a test identifier. `TestStatusColorRequiresAnEnabledTerminal` and terminal trials cover the default, `-no-color`, `NO_COLOR` and `TERM=dumb`.

## Spec

The independent design review finds all five terminal criteria met. The sole minor omission is the same help text for session selection. The command includes that text. `TestGuidedReviewDelegatesWithoutImplicitSaves` exercises all three decision writers. A live terminal trial covers going back, an edited draft, skipping and quitting. A pending queue takes priority. Status does not establish the freshness of an existing timeline against unrelated streams.

The standards review identifies four items, with merged size the sole blocker. The specification review identifies one help omission and no blocker. All are addressed.
