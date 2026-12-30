# Session reliability and performance, 28 December 2026

## Scope and records

This follow-up to the [intent comparison](2026-12-28-intent-comparison.md) covers the local working tree on `d48237e`, including the offline sample, browser and guided review. The starting point includes uncommitted work. The figures do not compare two releases. The [29 December review](2026-12-29-installation-and-playback.md) covers installer clean-up, playback, library performance and the latest register totals.

At the 28 December checkpoint the register contains 214 issues, 212 resolved, and 29 structured decisions. This pass accounts for 54 resolutions across 29 bugs, 22 performance issues and three usability issues, including defects in intermediate changes. Nine carry major severity. Eight decisions record the [status rule](../../work/decisions/dcn-2612281652088380-in-a-review-free-session-status-suggests.md), [pending reviews](../../work/decisions/dcn-2612281652094633-interactive-and-guided-review-save.md), [review revisions](../../work/decisions/dcn-2612281714482695-a-browser-verdict-belongs-to-the-entire.md), [browser navigation](../../work/decisions/dcn-2612281652104677-a-browser-action-belongs-to-the-session.md), [timeline reading](../../work/decisions/dcn-2612281652095860-summaries-and-reports-validate-timeline.md), [source order](../../work/decisions/dcn-2612281746243966-keep-event-numbering-tied-to-the.md), [local speech](../../work/decisions/dcn-2612281652109337-the-local-speech-path-rejects-incomplete.md) and [time display](../../work/decisions/dcn-2612281652119455-the-command-line-shows-the-actual-signed.md).

The repository setup and audit use v0.19.2. The separate command on the shell path reports v0.19.3. The strict issue audit checks 240 records without drift. All 20 shipped intents have review receipts. Five planned intents pass readiness. There are 21 closed specs and five open specs. The documentation check covers 15 documents with no blockers. The general lint reports no findings and lists `identity-positioning` and `site-gates` as skipped.

## Evidence and review

- With no pending review, [a terminal import after a merge](../../work/issues/resolved/iss-2612281629298728-after-a-merge-followed-by-a-terminal.md) changes the suggestion to `merge`. The saved timeline stays untouched. A chronological comparison distinguishes a new click from a copy of identical records. A [corrected clock origin](../../work/issues/resolved/iss-2612281714363438-a-corrected-start-time-in-a-newer.md) also triggers the check. Empty sources and copies preserving older timestamps cannot establish freshness.
- [Session-specific proposals](../../work/issues/resolved/iss-2612281622441916-proposals-copied-from-a-different.md) with a different session ID fail before review. Records without a session ID retain their existing interpretation. A [stale verdict](../../work/issues/resolved/iss-2612281703381508-a-cli-writer-can-commit-a-verdict-after.md) conflicts at the append lock. An [independent session](../../work/issues/resolved/iss-2612281714378203-a-blocked-append-for-one-session.md) can save while another writer holds that lock.
- The browser follows [the same visible quotation and IDs](../../work/issues/resolved/iss-2612281727172064-following-an-accepted-finding-can-select.md) as analysis, even across a page boundary. When two cited lines repeat a phrase, the [matching utterance](../../work/issues/resolved/iss-2612281728500954-a-finding-can-cite-context-from-an.md) takes precedence over imported context. On a 225-row transcript the selected line is at 204 seconds, on the final page of 25 rows.
- Signed offsets, [inclusive join boundaries](../../work/issues/resolved/iss-2612281635191241-a-click-within-a-0-3-second-join-at-0.md) and [missing speech ends](../../work/issues/resolved/iss-2612281703406230-a-timeline-row-with-a-negative-start-and.md) agree across consumers. With a [repeated words field](../../work/issues/resolved/iss-2612281721123133-a-repeated-words-field-can-shorten-a.md) the next utterance retains its full text and only its own timed words. Both Go JSON implementations reproduce the regression on the intermediate build.
- A coverage run exposes a timing-sensitive recording test. A separate check delays the status writer by 5.5 seconds after starting two simulated recorders. Each immediate device-open failure then produces a mid-session diagnosis in the baseline. Measuring the [individual recorder lifetime](../../work/issues/resolved/iss-2612281740552722-a-delay-between-recorder-exit-and-status.md) at exit gives both startup messages. A mixed early and late pair verifies both classifications. A separate [disk-full test](../../work/issues/resolved/iss-2612281740553700-the-simulated-short-write-test-leaves.md) restores the original file-size limit so the child can write coverage after the simulated failure.
- The packaged macOS arm64 executable runs with no helpers on the command path. With a read-only session directory and files, the sequence is `report` on the original timeline, `merge` after import, `report` after the manual merge, `report` after an identical re-import and `merge` after a clock correction. Status preserves the content, modification time, permissions and inode at every step. Only the manual merge and report change the displayed event count from zero to five.
- The CLI comparison covers 88 successful merges with identical timelines, 88 identical re-imports with read-only status checks and 22 matching refusals that leave the timeline intact. Across 72 synthetic sessions and six windows, 432 Markdown reports match byte for byte. Dedicated regression cases cover intentional corrections.

## Measurements

The trials use synthetic files on macOS arm64, Apple M4 Max, with Go 1.26.10. Each pair compares the relevant implementation with its immediate baseline. The tables give medians of five pairs with alternating order. The different rows measure separate changes and cannot be added together. Resident memory is the process peak from `/usr/bin/time -l`. Allocated bytes count cumulative Go allocation per operation.

| CLI case | Baseline peak, bytes | Revised peak, bytes |
| --- | ---: | ---: |
| Status, 155,000 events, timeline only | 113,590,272 | 27,656,192 |
| Report, same input | 113,950,720 | 46,825,472 |
| Status, identical newer interaction file | 92,504,064 | 64,323,584 |
| Status, one additional click | 97,533,952 | 64,487,424 |
| Merge, 155,000 chronological events | 71,303,168 | 55,050,240 |
| Merge, two overlapping runs of 77,500 events | 63,913,984 | 54,837,248 |
| Status, identical re-import of the two runs | 91,176,960 | 65,306,624 |
| Merge, 30,000 utterances with eight words each | 40,042,496 | 30,998,528 |

The event timeline occupies 13,683,895 bytes. The aligned transcript occupies 9,437,780 bytes. The timeline-only status check takes 0.16 seconds in both builds. The newer-input comparison has its own baseline after the freshness check, with disk traffic and decoded input costs that the timeline-only case does not incur.

| Benchmark or handler | Baseline B/op | Revised B/op |
| --- | ---: | ---: |
| `StatusWithTimeline/ordered`, 30,000 rows | 19,537,088 | 7,411,916 |
| `StatusIdenticalReimport`, 30,000 rows | 26,206,578 | 14,864,696 |
| `ReportPartition`, 8,192 mixed rows | 5,322,865 | 2,257,552 |
| `CheckMergeSize`, 30,000 events | 5,284,460 | 2,402,179 |
| `MergeUnordered`, 30,000 interleaved events | 4,567,893 | 2,886,001 |
| `ReadAlignedSpeech`, 8,000 utterances | 7,992,542 | 4,846,188 |
| `ReadSegmentSpeech`, 8,000 utterances | 2,862,763 | 2,595,104 |
| `RenderManyDrafts`, 750 drafts | 3,716,062 | 2,652,059 |
| `RenderOverlappingWindows`, 60 findings | 1,675,306 | 568,736 |
| `RenderLaterEvents`, 100 findings with 7,000 later clicks | 21,259,212 | 4,522,832 |
| `BrowserReviewSnapshot`, 500 findings | 1,748,303 | 1,268,978 |
| Browser report download, 14,861,035 bytes | 46,689,877 | 31,889,802 |

When a terminal import appends earlier events, the [merge reader](../../work/issues/resolved/iss-2612281746007540-appending-an-earlier-terminal-run-to-a.md) sorts positions in each unordered input. The first row of 4,096 events takes fewer than 32 allocations against 12,036. Together with the [ID formatter](../../work/issues/resolved/iss-2612281746016596-numbering-a-large-session-allocates-a.md), this reduces median time for the 30,000-event benchmark from 3.45 to 1.67 ms. The five larger merge pairs produce identical 13,643,403-byte timelines. The additional ordering pass applies only to out-of-order inputs.

The download measurement includes rendering, a local HTTP transfer and the client discarding the response body after a separate byte comparison. The [bounded transfer](../../work/issues/resolved/iss-2612281727161031-the-browser-copies-a-complete-markdown.md) takes 74.0 ms against 73.2 ms. Segment-only input takes 6.40 ms against 6.07 ms. The benefits in these cases are lower memory requirements. Timings vary with machine load.

The [terminal event parser](../../work/issues/resolved/iss-2612281649413375-parsing-a-long-terminal-recording.md) uses four allocations per event against nine. A 60,000-event import with 6,000 output records allocates 17,145,566 bytes against 25,870,374. In Firefox, extending a [timeline search](../../work/issues/resolved/iss-2612281629278870-adding-characters-to-a-timeline-search.md) from `pr` to `preferences` on 60,000 entries takes a median 4 ms against 73 ms across five samples. This measures synchronous input handlers only, excluding paint.

## Local speech

The [metadata query](../../work/issues/resolved/iss-2612281622454611-an-unrelated-media-annotation-crowds-the.md) returns 113 bytes for a synthetic file with 1,148,491 bytes of full probe output. [Incomplete conversions](../../work/issues/resolved/iss-2612281622457896-conversion-reports-success-on-the.md) and [empty audio](../../work/issues/resolved/iss-2612281622458455-a-wav-with-a-valid-header-and-no-samples.md) fail without replacing good input. Checking [unmerged interactions](../../work/issues/resolved/iss-2612281629255729-recognition-can-process-an-entire.md) costs an extra validation pass for that case. Five invalid inputs produce zero recogniser launches. Sessions with an existing timeline or audio alone avoid that extra pass.

A 30-minute synthetic recording with a 0.75-second offset yields 180 utterances and 181 events using the installed test binary, whisper.cpp and a local tiny English model. Recognition takes 199 seconds. The final speech starts at 1,790.75 seconds and the last click lands at 1,799.8 seconds. Cancelling a separate attempt preserves the recording and original evidence. The exported and CLI reports match across all 28,716 bytes.

In a parallel desktop and compact trial, elapsed times from start to saved session, visible speech and aligned playback are 196, 1,908 and 1,909 ms on desktop, and 220, 1,296 and 1,296 ms on the compact display. The corresponding recognition requests take 1,702 and 1,059 ms. Neither trial explains the [five-second observation](2026-12-28-local-interface-checks.md#test-limits). The [timing investigation](../specs/open/spc-2612281541275722-local-speech-timing.md) stays open. The other open issue concerns [printable terminal colour codes](../../work/issues/resolved/iss-2609120520334220-imported-terminal-output-keeps-ansi-csi-sequences-raw-report.md).

## Verification and limits

- Go 1.25.11, 1.26.10 and 1.27.5 pass vet and 798 top-level tests across 15 packages with zero skips. The race detector, alternative JSON implementation and a fixed shuffle on 1.26.10 also pass. Cross-package statement coverage is 92.5%.
- Firefox checks cover 1,440 × 900, 390 × 844, 320 × 640 and 1,024 × 768. These use disposable profiles, a simulated microphone and a recogniser fixture. The offline real-model trials are separate.
- A clean source export exercises the sample, terminal import, merge, report, drafting and mapping. Installer fixtures pass in sh, bash and dash. The four local macOS and Linux archives for arm64 and amd64 match their generated checksums. Only macOS arm64 receives a native install check.
- Physical microphones, Safari, mobile devices, a full WhisperX installation, hosted checks, signing and publication are outside these trials.

### Commands for local checks

These commands use the local media tools and Firefox.

```sh
go test -count=1 -shuffle=20261228 ./...
go test -count=1 -race ./...
go test -count=1 -coverpkg=./... -coverprofile=.abcd/.work.local/scratch/session.cover ./...
go tool cover -func=.abcd/.work.local/scratch/session.cover
GOEXPERIMENT=jsonv2 go test -count=1 ./...
go test -count=1 ./internal/webui/testdata/browser
go test -run '^$' -bench 'Status|ReportPartition|CheckMergeSize|MergeUnordered|ReadAlignedSpeech|ReadSegmentSpeech|RenderManyDrafts|RenderOverlappingWindows|RenderLaterEvents|BrowserReviewSnapshot' -benchmem -benchtime=5x -count=5 ./internal/...
```
