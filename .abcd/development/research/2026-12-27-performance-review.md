# Performance review, 27 December 2026

The register covers 40 distinct resource costs in the worktree based on `d48237e`.
The baseline is a local snapshot with the installation and reliability changes
already present. Shared fixes count once, even when several commands benefit.
The figures describe the specified workloads. Allocated bytes measure cumulative
allocation per operation. Elapsed time is measured separately.

## Command measurements

Five paired runs alternate executable order on macOS arm64 with Go 1.26.10.
The table gives median elapsed time at 0.01 second resolution. Each pair
produces identical Markdown, JSONL and drafting output. The sample session
also yields identical output across 12 comparisons including all three review
modes. The synthetic report comparison covers 96 sessions and six windows per
session, totalling 2,451,498 identical bytes. Text display functions match
the baseline for every Unicode code point and 20,000 seeded byte strings.

| Command and workload | Baseline | Updated |
| --- | ---: | ---: |
| `import`, 50,000 terminal events | 0.24 s | 0.18 s |
| `merge`, imported events | 0.08 s | 0.07 s |
| `report`, 60,000 timeline entries | 0.09 s | 0.08 s |
| `draft-tests`, 20,000 entries and 500 confirmed findings | 0.03 s | 0.03 s |

## Capture and import

The capture benchmarks use 150 ms samples. File and operation counts come
from focused tests. Row 8 includes the same bounded file reader for manifests.
Row 15 covers diagnostic buffering for both recording and transcription.

| # | Cost and correction | Baseline → updated | Check |
| ---: | --- | --- | --- |
| 1 | Demo shutdown leaves both capture streams open. Shutdown closes them under the append lock, which excludes client responses and diagnostic writes. | 2 open handles → 0 | `TestShutdownReleasesCaptureStreams`, `TestCaptureAllowsShutdownDuringResponse` |
| 2 | Raw event uploads seek and write for each row. One append covers a validated batch and preserves complete lines on a short write. | 512 seeks and writes → 1 of each | `TestBatchAppendsOnce` |
| 3 | Serving the embedded page copies its contents on every request. The handler reuses the embedded bytes and sends only headers for HEAD. | 9,760 → 32 B | `BenchmarkDemoPage`, `TestPageHeadSendsOnlyMetadata` |
| 4 | Demo capture decodes each interaction separately for validation and sizing. Both operations use the same decoded record. | 36,390 → 31,941 B for a 4 KiB interaction | `BenchmarkDemoInteraction` |
| 5 | Cast parsing decodes the timestamp, code and text separately. Decode into a typed tuple in one pass and check its arity. | 944 → 344 B per tuple | `BenchmarkCastParseOutput` |
| 6 | Sizing repeats for each output line at one timestamp. Reuse the envelope budget until the timestamp changes. | 78,514 → 785 B per 100 lines | `BenchmarkCastLineBudgets`, `TestCastBudgetRefreshesWithFrameTime` |
| 7 | Accumulating a long terminal line repeatedly copies its prefix. Reserve space when the line fits even at maximum JSON expansion. | 1,542,164 → 296,177 B for 288 KiB | `BenchmarkCastLongLine` |
| 8 | Re-import and manifest loading repeatedly grow and copy whole files. Reserve bounded space from the open descriptor and check the actual read. | 2,283,763 → 1,104,337 B per re-import read, 1,031,936 → 664,448 B for a long manifest | `BenchmarkCastPriorOutput`, `BenchmarkSessionIO/Manifest` |
| 9 | Rewriting terminal output stages each encoded row in its own buffer. Encode into the replacement buffer and check each appended span. | 1,072,590 → 912,404 B per 256 records | `BenchmarkCastRewrite` |

## Timeline, transcription and reporting

Component benchmarks use the median of three 300 ms samples. The file budget,
ID index and report field comparisons isolate each change with the earlier
optimisations in both samples. The report partition comparison excludes the
field rendering changes. Model and device checks count resolver calls and
probes. They do not measure speech recognition speed.

| # | Cost and correction | Baseline → updated | Check |
| ---: | --- | --- | --- |
| 10 | Sizing one entry invokes a complete merge. Use the speech and event constructors directly. | 14 → 9 allocations per pair | `BenchmarkSingleEntries` |
| 11 | Measuring an event ID after ordinal 999 formats its digits. Count the extra decimal places arithmetically. | 1 → 0 allocations per ID | `TestEventIDGrowthAtDigitBoundaries` |
| 12 | Size checks encode the rest of a session after the total already exceeds the limit. Stop at the first excess. | 55,014,536 → 17,458,857 B for 48 one-MiB events | `BenchmarkCheckSizeOverBudget` |
| 13 | Ordered inputs incur a complete stable sort. Interleave ordered streams with speech first on ties and retain sorting for unordered input. | 1.574 → 1.221 ms per 8,192 entries | `BenchmarkBuildEntriesOrdered`, `TestBuildEntriesInterleavesStableTies` |
| 14 | Merge builds a second ID index. Check event IDs against the transcript index. | 12,475,612 → 11,601,060 B per 8,192 events | `BenchmarkMergeEventIDs` |
| 15 | Small diagnostic writes shift an entire retained window. A shared circular buffer keeps the latest 8 KiB. | 301.828 → 8.031 µs per 4,096 writes | `BenchmarkDiagnosticLines`, `TestIncrementalWrites` |
| 16 | The local transcription backend searches the model cache again after conversion. Pass the resolved path to the process. | 2 searches → 1 | `TestWhisperCppReusesResolvedModel` |
| 17 | Device selection searches for GPU tools even for explicit devices and macOS. Probe only for eligible automatic selection. | 1 probe → 0 | `TestComputeProbesOnlyForAutoDevice` |
| 18 | Unused word end and confidence values each allocate a pointer. Decode them as numbers and preserve type checks. | 58 → 0 additional allocations for 29 words | `TestWhisperWordMetadataAllocation` |
| 19 | Segment and word arrays grow repeatedly despite known lengths. Reserve segment space and allocate word storage on the first accepted word. | 1,958,870 → 808,746 B per 1,000 segments of 29 words | `BenchmarkMapSegments`, `TestAlignedWordStorage` |
| 20 | Report partitioning copies both streams and stores all joins. Index events by pointer and match each speech entry as it renders. | 11,002,770 → 9,577,810 B per 8,192 entries | `BenchmarkReportPartition` |
| 21 | Event rendering builds fragments and copies joined lines. Append fields directly to the report. | 10,333,110 → 8,153,059 B per 256 events with 4,000-byte values | `BenchmarkReportEventFields` |
| 22 | Speech rendering formats the same field for both visibility and display. Check the rendered result once. | 12,288 → 8,192 B | `BenchmarkReportSpeechText`, `TestSpeechRenderingSinglePass` |

## Analysis, drafting, mapping and review

These component samples run for 30 iterations with the same session and
timeline packages in both builds. Statement counts for searches use a
single iteration with coverage counters.

| # | Cost and correction | Baseline → updated | Check |
| ---: | --- | --- | --- |
| 23 | A five-line source preview loads and splits a 1 MB file. Check the descriptor size and scan only through the requested context. | 4,005,632 → 10,024 B | `BenchmarkSnippet` |
| 24 | Counting source lines allocates two buffers. Read bounded chunks directly into one stack buffer. | 70,096 → 440 B for 2 KB | `BenchmarkCountSourceLines` |
| 25 | Building a short issue title copies the full quote twice. Keep only the first 80 runes and check for overflow. | 92,448 → 288 B for a 17 KB quote | `BenchmarkIssueTitle` |
| 26 | Issue steps scan later events that cannot precede the finding. Stop at the first later timestamp. | 501 entries inspected → 2 | `BenchmarkIssueSteps` |
| 27 | Rendering drafts and reviewing references repeatedly search all findings. Index displayed IDs once. | 281,625 comparisons → 750 inserts and 750 lookups | `BenchmarkRenderManyDrafts` |
| 28 | Overlapping evidence windows repeatedly serialise the same event. Reuse its span in the request by entry identity. | 65,459 → 5,995 allocations for 60 windows | `BenchmarkEmitOverlappingWindows` |
| 29 | Analysis rebuilds an ID index and sorts for order-independent checks. Reuse validated file positions. | 5,384,384 → 4,514,205 B for 4,096 entries | `BenchmarkTimelineForIngest` |
| 30 | Quote checks collect every cited utterance in a temporary list. Match in place while checking all IDs. | 5 → 0 allocations for 64 citations | `BenchmarkValidateCitedQuote` |
| 31 | Ingest serialises every accepted record twice. All three commands commit the exact checked bytes, with error labels generated only on failure. | 1,000 → 500 finding encodes | `BenchmarkIngestFindings` |
| 32 | Review retains all drafts and decisions to verify one target under lock. Validate the full stream but retain only selected records. | 1,601,022 → 1,080,575 B for 750 drafts | `BenchmarkVerifyDraft`, `TestParseTargetsRetainsOnlyRequestedFindings` |

## Session storage and text

The session and CLI benchmarks use the median of three 180 ms samples with
one logical processor. The file reader estimates row count only at a capacity
boundary. Its growth limit prevents short rows at the start of a file from
dictating an excessive reservation when a long paste follows.

| # | Cost and correction | Baseline → updated | Check |
| ---: | --- | --- | --- |
| 33 | Ordinary text incurs Unicode lookup, inline copies and a split and join for diagnostics. Use a printable ASCII check, preserve permitted newlines in place and start escaping only at the first trigger. | 2,241 → 173 ns per plain sample, 640 → 0 B inline and 992 → 0 B multiline | `BenchmarkSessionText`, `TestPlainTextDoesNotNeedScratchStorage` |
| 34 | Testing whether a code span is empty builds the entire displayed string. Stop at the first visible rune. | 48 → 0 B per field | `BenchmarkSessionText/Presence` |
| 35 | JSONL measurement and writing each copy a whole encoded record. Count encoder bytes directly and forward only in-budget data to the staged output. | 335,953 → 48 B to measure and 342,238 → 6,305 B to write 320 KiB | `BenchmarkSessionIO/Measure`, `BenchmarkSessionIO/Write` |
| 36 | Loading records allocates a temporary object per row and repeatedly grows the result. Decode into the result, bound growth and size scanner buffers to the workload. | 4,612,569 → 2,761,173 B per 8,192 rows, 66,016 → 4,576 B for a short decision check | `BenchmarkSessionIO/Read`, `BenchmarkSessionIO/ShortFile`, `TestReadJSONLSkewedRecordSizes` |
| 37 | Appending after an unterminated line reads a whole 4 MiB tail. Search backwards in blocks only to the delimiter or line limit. | 4,194,305 → 4,097 bytes read for a delimiter 19 bytes from the end | `TestCheckFramingStopsAtNearbyNewline`, `TestCheckFramingLastAllowedDelimiter` |
| 38 | The answer decoder buffers a complete nested array and copies unused metadata. Decode records individually and consume metadata without retaining it. | 392,704 → 265,736 B for 1,024 records, 2,086,648 → 1,750,752 B for long metadata | `BenchmarkSessionIO/ReadAnswer`, `BenchmarkSessionIO/Metadata` |
| 39 | Duplicate-key checks allocate tokens for every scalar in a list. Inspect nested objects while consuming scalar lists as a unit. | 81 → 44 allocations for a five-step draft | `BenchmarkSessionIO/RecordKeys`, `TestAnswerKeyCheckIncludesObjectsInArrays` |
| 40 | Saving a document converts the full string to bytes. Write the string through the same atomic staging path. | 886,971 → 2,191 B for an 864 KiB document | `BenchmarkWriteDocumentFile` |

## Verification

`go test -count=1 ./...` and `go test -count=1 -race ./...` each pass 657
top-level tests across 13 packages. The optional audio conversion integration
test requires FFmpeg and skips on this machine. The checks include formatting,
vet, the offline installer, source installation and four local release archives
for macOS and Linux on amd64 and arm64. Only the native archive runs here.
