# Local privacy, reliability, and performance checks

The review from `8f04fb1` through `3f2bd5b` adds 100 resolved entries
to the issue register. They comprise 71 bugs and 29 technical debt items,
including test, documentation, and release checks. Each entry identifies
the affected code and the evidence for its resolution. The figures below
use synthetic sessions on one computer. They describe individual changes
within that range, with the control and candidate measured together.

## Local access and evidence

- New library and session folders [request owner-only access](../../work/decisions/dcn-2612292314561773-new-library-and-session-folders-request.md).
  Existing folders retain their permissions.
- The [private launch link](../decisions/adrs/2612292328361702-limit-browser-access-to-the-active.md)
  opens the library. A bare address leaves the tab locked. The automatic
  opener uses a short-lived, single-use link. Media and download links
  authorise one resource and remain sensitive while the server runs.
- [The 64 MiB ceiling](../../work/decisions/dcn-2612292334363893-bound-model-requests-and-issue-drafts-at.md)
  applies to the expanded model request, issue drafts, and rendered test
  plan. Overlapping evidence can exceed the limit even in a small session.
  Rejection preserves the destination and gives guidance on reducing input.
- [Publication checks](../../work/decisions/dcn-2612300106566352-recheck-the-timeline-or-findings-at.md)
  reject a model answer when the evidence changes during review. In 12
  pairs of simultaneous browser decisions from two servers on the same
  session, exactly one save per pair succeeds. Its revision matches disk.

## Evidence processing

The controls use `399c555` with the same benchmark fixtures. Each cell is
a median across six paired runs of 30 operations with two Go workers.
Run order alternates. Bytes measure cumulative allocation per operation.

| Operation | Control bytes | Candidate bytes | Control ms | Candidate ms |
| --- | ---: | ---: | ---: | ---: |
| Reject 50,001 answer rows | 7,044,866 | 388,649 | 4.16 | 0.07 |
| Index 4,096 timeline entries | 2,921,120 | 1,338,110 | 3.57 | 3.36 |
| Reimport 2,048 terminal events alongside clicks | 6,969,168 | 4,215,364 | 15.66 | 8.85 |
| Rewrite 256 terminal events | 421,112 | 204,433 | 0.97 | 0.43 |
| Ingest 500 valid findings | 2,520,043 | 2,449,721 | 3.02 | 3.11 |

The small increase in valid ingestion time accompanies a 3% reduction
in allocated bytes. The largest saving is on rejected input. Counting
the answer rows first reduces allocation calls from 50,050 to 44.

Nine paired CLI renders of 900 findings over 52,000 speech rows give
identical issue text. Median elapsed time falls from 61.25 to 42.46 ms.
With a single finding it stays near 38 ms.

## Browser measurements

| Operation | Control | Candidate | Method |
| --- | ---: | ---: | --- |
| List 32 sessions alongside 4,096 unrelated files | 3.23 ms | 2.82 ms | Median of 24 authenticated requests per build |
| List 512 sessions with no other entries | 10.59 ms | 10.60 ms | Same check, identical JSON |
| Save a review in a 500-finding session | 4.30 ms | 2.81 ms | Median of three run medians, 21 saves each |
| Save a review in a 900-finding session of about 7.9 MB | 95.76 ms | 62.02 ms | Three run medians, four saves each |
| Open 24,000 annotated utterances | 141.3 MiB | 47.0 MiB | Median peak resident memory over 12 pairs |
| Open 24,000 clicks | 39.3 MiB | 39.3 MiB | Same memory check |

Discarding unused annotations during decoding saves memory. Median
elapsed time for the annotated session rises from 143.5 to 149.5 ms.
For clicks alone it rises from 52.5 to 53.5 ms.

Cancellation after 25 ms reduces median server CPU time over three
pairs from 150 to 30 ms for session details, 250 to 30 ms for analysis,
and 120 to 30 ms for each export format. A second export check 40 ms
after cancellation returns a busy response in all six control cases
and succeeds in all six candidate cases. Separate completed requests
give identical analysis, reports, and ZIP contents for the sample,
a fresh recording, and a long timeline where applicable.

## Playback, review, and export checks

The range from `3f2bd5b` to `dca416a` adds eight resolved bugs and four
technical debt records. The combined register for this review contains
112 resolutions, including 79 bugs. Each comparison below isolates the
corresponding change on the same computer.

| Operation | Control | Candidate | Method |
| --- | ---: | ---: | --- |
| [Filter 1,500 sessions to 1,484 and back](../../work/issues/resolved/iss-2612300242596438-filtering-a-1-500-session-library-down.md) | 23.1 ms | 1.1 ms | Nine trials including layout |
| [Filter 900 findings to 891 and back](../../work/issues/resolved/iss-2612300306351376-the-findings-filter-removes-and-rebuilds.md) | 75.5 ms | 2.1 ms | Seven trials including layout |
| [Repaint 24,000 utterances on a 566-pixel track](../../work/issues/resolved/iss-2612300315543140-the-timeline-paints-24-000-rounded.md) | 20.4 ms | 2.5 ms | Nine trials with canvas readback |
| [Check a ZIP with 48,000 timeline rows](../../work/issues/resolved/iss-2612300327027078-checking-a-complete-zip-before-download.md) | 92.45 ms | 72.25 ms | Eight pairs in alternating order |
| Peak resident memory during that ZIP check | 34.9 MiB | 16.4 MiB | Same pairs, one process per measurement |

Times and memory figures are medians. A finding that stays visible
through a filter change keeps its selected duplicate target. The speech
track paints 555 marks and keeps every utterance searchable. A
[recording with no initial duration](../../work/issues/resolved/iss-2612300321059444-a-screen-recording-reports-an-unknown.md)
reports 5.299 seconds during playback. The clip ends at that point, inside
the requested 2.1 to 7.4 second interval.

The ZIP check scans the timeline without formatting Markdown. Fifteen
cases give matching status codes for the check and the download, including
a malformed last row, an oversized line, and a changed inventory. The
sample, recording-only session, and long timeline give byte-identical
reports and ZIPs across the two builds.

The CLI saves exactly 67,108,864 bytes for each of the test request,
mapping request, rendered plan, and issue draft fixtures. Adding a single
byte leaves the existing file unchanged and sends no partial document to
standard output. The four JSON examples from the analysis, test drafting,
and mapping guides complete a separate review using the sample evidence.

## Limits of the evidence

Two independent profiles transcribe a 7.39-second synthetic clip with
a local Tiny English model. The recognition requests take 519 ms at
1,170 pixels and 502 ms at 390 pixels. Both sessions contain one speech
entry and one aligned click. Their timelines and reports match the CLI
output byte for byte. These results cannot account for the three
[earlier timing observations](2026-12-29-installation-and-playback.md).

The [model language mismatch](../../work/issues/resolved/iss-2612300016529006-a-local-tiny-english-model-overrides-an.md)
and [logo clearance](2026-12-29-waveform-screening.md) remain open in the
release preview at `3f2bd5b`. The review uses synthetic evidence and
excludes physical microphone and screen permission prompts.
