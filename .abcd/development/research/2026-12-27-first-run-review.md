# First-run and reliability review, 27 December 2026

The baseline is a local snapshot of the worktree based on `d48237e`, including
the [reliability](2026-12-27-reliability-review.md) and
[performance](2026-12-27-performance-review.md) changes. The measurements
below isolate the additional work. All session data is synthetic.

## First run

The standalone executable contains six named inputs from
`examples/sample-session`, totalling 7,152 bytes. The manifest, transcript,
interactions, findings, test drafts and code references are the inputs.
Ordinary merge and report generation produce the remaining two files.
The report covers 10 utterances and 10 events. The rendered plan includes
`T-001` and `T-002`.

| Reproduction | Result |
| --- | --- |
| Start from an empty directory with no tools on PATH | The installed binary creates the sample, renders a test plan and renders issue drafts. Repeating merge and report produces identical files. |
| Run eight samples concurrently after editing a report | Nine independent directories contain 72 files. The edited report retains its exact contents. |
| Run the same sample from source twice | Both the temporary and cached Go executable produce reusable commands. The commands run from the checkout root and from `cmd/testimony`. |
| Put an older executable on PATH or use a custom install directory | The sample, demo and recording instructions keep the chosen executable. The shell trials cover relative paths, spaces, apostrophes, tabs, leading dashes and trailing newlines. |
| Put a parent component immediately after a directory link | The session and its report land in the parent selected by the filesystem. Reopening the session selects that same folder. |
| Request help without a home directory or capture tools | The global flags and per-command help return before any session work. An explicit `-out` still creates a sample. |
| Close the stdout reader before launching the executable | The process returns 1, reports the failed write and identifies saved work. Recording startup refuses to launch without its instructions. Later failures still finalise active capture. |

## Reliability checks

| Failure | Behaviour and regression evidence |
| --- | --- |
| A missing install utility or an occupied destination wastes a release download | The offline installer rejects both cases before its first request. A launch failure leaves the existing executable in place. The printed source command honours the original `--dir`. |
| A relative PATH entry breaks after changing directory | The installer tests resolution from another directory. A combined export covers a separate speech tool directory. A colon in the directory triggers full-path guidance. |
| A repeated installation reinstalls tools, or an optional step runs out of temporary space | Fixtures find user-local tools, avoid duplicate requests and retain the working CLI on optional failures. Linux multimedia selection uses the same architecture as archive selection. |
| An Apple Silicon Mac cannot run the [publisher's Intel-only build](https://evermeet.cx/ffmpeg/apple-silicon-arm) | The installer checks whether Intel programs run and offers a native option where available. Tests cover both possibilities with and without a package manager. |
| Local Go 1.22.12 produces a Mac binary that fails at launch with a missing `LC_UUID` | The default cgo build reproduces this on the test Mac. The release build with `CGO_ENABLED=0` runs. The system linker also runs the normal and race tests. [Go 1.24 and later](https://go.dev/doc/go1.24#linker) include the identifier by default. |
| An inferred, damaged manifest permits a write | `TestCorruptInferredManifestStopsWrites` protects review and ingest. The CLI distinguishes a missing timeline from an invalid one. |
| A failed recording or demo status write hides another error | The CLI retains recorder and shutdown diagnostics and the saved location. Tests exercise short writes, a closed reader, a simulated recorder and a loopback server. |
| A missing recording or read-only destination is diagnosed only after expensive work | Recording validation and destination checks precede recognition, conversion or metadata probing. An empty conversion preserves the original audio, offset and transcript. |
| A metadata probe stalls or a hidden GPU triggers the wrong device selection | The probe has a 15-second deadline and a 2-second pipe close allowance. Auto mode respects hidden devices. Empty and missing model files receive distinct diagnostics. |
| A blank speaker or inverted time span makes a transcript inconsistent with merge | The mapper supplies the default speaker and clamps negative duration. Real FFmpeg and ffprobe trials cover M4A, MOV and WAV with stub recognisers. |
| Cast grouping crosses a boundary too early | Tests distinguish 249.999 ms from 250 ms and 999.999 ms from one second. A negative 0.5005-second offset rounds to −501 ms. Over-budget and read-only imports stop early. |
| Time display rounds a value just below half a second up | Report, review, drafting and mapping share the signed clock. The nearest representable value below 0.5 renders as `00:00`. |
| A review command sends an operator back to an empty queue | The CLI distinguishes unreviewed items, corrections by ID, empty input, reference captures and missing anchors. Retyping an unchanged draft records acceptance. |
| Model instructions disagree with ingest | Request tests cover field names, mode defaults, optional status, record counts and evidence. Review keeps the file, line and type information in 13 malformed-record comparisons. |
| A pointer-only JSON method changes the written size | `TestEncodedLenMatchesWriteJSONL` measures the same addressable record as the writer. Its nested-field example measures and writes 35 bytes. |

## Command measurements

The table gives median elapsed milliseconds on macOS arm64 with Go 1.26.10.
After a warm-up, 15 pairs alternate which executable runs first. Each pair
compares the complete report, interactions and timeline. The draft request
differs on one line describing the capture mode default.

| Command and workload | Baseline | Worktree |
| --- | ---: | ---: |
| `import` of 50,000 terminal events into the same session | 175.066 | 138.412 |
| `merge` of the imported stream | 75.829 | 48.990 |
| `report` on 60,000 timeline entries | 75.405 | 67.191 |
| `draft-tests` on 20,000 entries and 500 confirmed findings | 30.439 | 27.953 |
| `version` | 4.780 | 5.165 |

A separate 101-pair startup check with stripped, cgo-free binaries measures
4.916 and 5.058 ms for `version`. The complete binary grows from 6,958,194 to
7,009,666 bytes across all changes in this pass. With an empty PATH, 52 calls
produce 52 reports. The median of the 51 timed `sample` calls is 6.552 ms.
These timings describe the local fixtures and filesystem.

## Resource measurements

Individual tests and benchmarks isolate the changes below. Allocated bytes
are cumulative per operation. Rows measuring successive changes to the same
workload have different starting points and do not add together.

| Workload | Baseline → updated | Check |
| --- | ---: | --- |
| Write 8,192 records without copying every row into an interface | 8,217 → 24 allocations | `BenchmarkSessionIO/WriteMany` |
| Flush 512 KiB of transcript or review records | 128 → 8 destination writes | Counting writer on both publication paths |
| Merge 8,192 events using typed payloads in wire order | 7,845,370 → 5,027,060 B | `BenchmarkMergeEventIDs` |
| Read 8,192 short rows with the original JSON implementation | 2,761,204 → 996,145 B | `BenchmarkSessionIO/ReadPlain` |
| Read the same rows with Go 1.27.5's v2 implementation | 3.385 → 2.734 ms, 32 → 21 allocations | Direct unmarshalling avoids the extra streaming decoder |
| Accept an already sorted 60,000-entry timeline | 165,860 → 24,909 ns, 3 → 0 allocations | `BenchmarkSortMergedTimeline` |
| Render 256 events with long values | 7,078,596 → 2,418,655 B | `BenchmarkReportEventFields` |
| Format a signed timestamp | 75.51 → 13.90 ns | `BenchmarkReportClock` |
| Select 750 draft candidates without rebuilding the status map | 441,112 → 172,320 B | `BenchmarkDraftEligibility` |
| Emit 60 overlapping evidence windows | 3,616,728 → 1,168,763 B | `BenchmarkEmitOverlappingWindows` |
| Read 750 draft proposals and their decisions | 1,720,544 → 1,222,785 B | `BenchmarkReviewRecords/Drafts` |
| Render 750 decided drafts | 4,719,864 → 3,712,133 B | `BenchmarkRenderManyDrafts` |
| Re-import a cast alongside 2,048 clicks | 13,418,312 → 9,066,400 B | `BenchmarkCastMixedReimport` |
| Stop an oversized cast import | 265,288,760 → 70,803,744 B | `BenchmarkCastOverBudget` |

## Standards

Independent review reproduces and closes the executable selection, quoted
temporary directory and nonprinting path issues. A real closed pipe exposes
a process-level failure that a failing writer alone cannot reveal. The
subprocess tests exercise the entry point and saved-output diagnostics.
The generic reader retains whole-line validation before custom callbacks.
The v1 decoder optimisation is confined to short, plain timeline records.
The v2 reader uses the standard library directly.

## Spec

The offline sample works from an installed binary with no checkout. Go
1.22.12, 1.25.11, 1.26.10 and 1.27.5 agree on all eight files after normalising
the generated identity, and on nine outputs from one shared session. The
baseline comparison also covers 576 report layouts (2,451,498 identical
bytes) and 82 merge fixtures (48,435 identical rows).

Each toolchain passes 712 top-level tests in 14 packages in both ordinary
and race builds, with zero skips. Go 1.22 uses the system linker on this Mac
and passes a further ordinary run with cgo disabled. Shell checks cover
56 documentation examples under four shells and synthetic and native
installer archives under three. The four local macOS and Linux release
archives pass checksum verification. Native execution covers macOS arm64.

The live demo trial sends a synthetic click and raw batch, verifies the
active-session lock, stops the server and runs the printed commands.
Audio conversion uses real media tools and synthetic signals. Physical
recording devices, live speech models and hosted publication are outside
these checks.
