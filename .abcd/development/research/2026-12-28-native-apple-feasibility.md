# Native and web options for Testimony, 28 December 2026

## Decision and effort

The easiest Mac interface is a local web page that Testimony serves itself.
The strongest fit for independent recording on all three Apple devices is
one SwiftUI app with platform-specific recording controls. A standalone
web app is attractive when someone needs to open a link and work with a
recording they already have.

Estimates assume one experienced engineer and an internal pilot. Each
estimate includes opening the sample, importing a recording and optional
interaction log, local transcription with available model assets, a
seekable timeline, reviewing existing findings and exporting Markdown.
The ranges are planning estimates. Device results can change them.

| Route | Engineering time | Where the work runs | Main remaining cost |
| --- | ---: | --- | --- |
| Local web interface on Mac | 1–3 weeks | A browser displays the session. The installed Go process and existing speech tools process it on the same Mac. | Packaging the speech engine and model for people without a developer setup. A phone still depends on the Mac if it uses this engine. |
| Standalone web app on Mac, iPad and iPhone | 4–7 weeks | Each browser processes its own recordings after preparing the app and model. Static hosting suffices for distribution. | Browser storage, media decoding, resumable processing, performance on older phones and replacements for native file operations. |
| Native SwiftUI app on Mac, iPad and iPhone | 5–9 weeks | Each device records and processes locally. The estimate assumes a small bridge to the existing Go modules. | Apple framework integration, the bridge, model packaging, adaptive layouts and device testing. |

The estimates exclude sustained cross-app screen capture, automated
analysis, terminal import, source mapping, generating regression tests,
distribution and store review. For a native product with recording,
recovery, model setup and a tested release on three platforms, a reasonable
initial allowance is 3–5 months in total. Full CLI parity and automatic
analysis need separate estimates once model quality is measurable.

## What carries across

The [session format](../../../docs/reference/session-directory.md) is the
shared contract. Each client needs the same identity, epoch anchor, audio
offset, event ordering, transcript time ranges and optional word timings.
The default report window is 2.5 seconds. A new edit must retain earlier
human decisions. The [sample](../../../examples/sample.go) supplies six
portable inputs and a deterministic comparison for the timeline, report
and accepted tests. It contains no recording, so it cannot measure speech
recognition quality.

A compile-only check with Go 1.26.10, module downloads disabled and cgo off
covers the session, timeline, report, analysis, draft, review and code
reference packages. They compile for `darwin/arm64` and `ios/arm64`.
For `js/wasm`, the [session reader](../../../internal/session/session.go)
and [record writer](../../../internal/session/records.go) require file
flags and locks that the target lacks, including `O_NOFOLLOW` and `Flock`.
The check covers packages only. No Swift bridge, app bundle or browser
runtime is under test.

For SwiftUI, a small package can expose session operations using simple
values that [Go mobile bindings](https://pkg.go.dev/golang.org/x/mobile/cmd/gomobile)
can package as an XCFramework. One useful proof is opening the sample,
running merge and rendering the report on a physical iPhone from Swift.
If packaging or file coordination proves difficult, the existing fixtures
and CLI provide reference results for a Swift implementation. Linux keeps
its CLI in either case.

## Web feasibility

The [demo](../../../internal/demo/demo.go) already serves an embedded page
and accepts instrumented interactions on the same machine. It has no
session library or report editor. A local interface can call the existing
Go functions directly and display their results. The optional replay script
in the demo comes from a CDN. A disconnected build needs to include that
asset locally or omit replay. If a phone uses the Mac's speech engine,
its audio travels to the Mac.

A standalone web app can run [Whisper in WebAssembly](https://github.com/ggml-org/whisper.cpp/blob/master/examples/whisper.wasm/README.md)
in a worker. [WebGPU in Safari](https://webkit.org/blog/17333/webkit-features-in-safari-26-0/#webgpu)
offers an acceleration option for compatible engines. Show “Ready offline”
only after verifying that the runtime, weights and app assets are present.
Process recordings in bounded chunks and retain the last completed time
range. [WebKit's storage policy](https://webkit.org/blog/14403/updates-to-storage-policy/)
allows eviction under pressure. Provide a single explicit session export
to Files and a matching import. Keep the recording recoverable independently
of a cached model.

[Safari on iOS 27 supports display capture](https://github.com/mdn/browser-compat-data/blob/main/api/MediaDevices.json#L138-L191).
The [device report](https://github.com/mdn/browser-compat-data/issues/30654)
confirms a picker and video stream. Test microphone continuity, switching
apps and standalone Home Screen operation separately. [Background pages
can suspend](https://webkit.org/blog/8970/how-web-content-can-affect-power-usage/)
and [recorder callbacks can arrive late](https://developer.mozilla.org/en-US/docs/Web/API/MediaRecorder/dataavailable_event).
Use media timestamps for synchronisation. The number of callbacks is an
unreliable clock.

## Native Apple feasibility

A native app can record, transcribe and review a session locally on all
three platforms. Two requirements determine the scope. Recording another
app's screen provides video evidence. Identifying the exact control a
participant uses requires a separate event source. Local inference also
depends on which models are present when the device goes offline.

### Interface

Apple's [Liquid Glass guidance](https://developer.apple.com/documentation/technologyoverviews/adopting-liquid-glass)
places the material on navigation and controls. Standard SwiftUI bars,
sidebars and sheets adopt it through the platform SDK. A
[split view](https://developer.apple.com/documentation/swiftui/navigationsplitview)
can show a session library, playback with a synchronised transcript and a
finding inspector on a Mac or wide iPad. At narrow widths the columns
collapse into a navigation stack. Keep the transcript on a stable background
and test Reduce Transparency, larger type and keyboard navigation.

### Recording and consent

| Use case | Platform capability | Implication for Testimony |
| --- | --- | --- |
| Voice only | [AVAudioEngine](https://developer.apple.com/documentation/avfaudio/avaudioengine/inputnode) supplies microphone buffers. [AVAudioApplication](https://developer.apple.com/documentation/avfaudio/avaudioapplication/requestrecordpermission%28completionhandler%3A%29) handles recording permission. | Declare the microphone purpose, check for a usable input and show a level meter before starting. Keep import and sample review available without microphone access. |
| Screen and voice on Mac | [ScreenCaptureKit on macOS](https://developer.apple.com/documentation/screencapturekit/capturing-screen-content-in-macos) supports display, application and window filtering and a [microphone output](https://developer.apple.com/documentation/screencapturekit/scstreamoutputtype/microphone). | Let the participant select the narrowest useful source. Keep a separate voice track for transcription. |
| Screen and voice on iPhone and iPad | [ScreenCaptureKit](https://developer.apple.com/documentation/screencapturekit) supports iOS and iPadOS 27 without a ReplayKit broadcast extension. [Apple's iOS 27 sample](https://developer.apple.com/documentation/screencapturekit/capturing-screen-content-on-ios) offers current-app and full-display modes through the system picker. | For full-display capture across app switches the sample declares the `screen-capture` and `audio` background modes and activates an audio session. Test switching apps, interruptions and stopping from system controls on real devices. |

[App Review Guideline 2.5.14](https://developer.apple.com/app-store/review/guidelines/#software-requirements)
requires explicit consent and a clear recording indication. Show which
sources are active, provide a conspicuous stop action and support discarding
a take. Apple's [stream outputs](https://developer.apple.com/documentation/screencapturekit/scstreamoutputtype)
and [frame metadata](https://developer.apple.com/documentation/screencapturekit/scstreamframeinfo)
cover media, timing and image geometry. They supply no semantic button
identifiers, selectors or navigation routes. Use explicit instrumentation in
participating apps or timestamped observer markers. Label human annotations
and inferred events separately from observed interactions.

### Local speech and analysis

[SpeechAnalyzer](https://developer.apple.com/documentation/speech/speechanalyzer)
and [SpeechTranscriber](https://developer.apple.com/documentation/speech/speechtranscriber)
support audio streams and file transcription. Check hardware availability
and installed locales separately from downloadable languages. Apple describes
[on-device transcription](https://developer.apple.com/videos/play/wwdc2025/277/)
with system-managed [language assets](https://developer.apple.com/documentation/speech/assetinventory)
that can require a download. A guarantee of transcription on a fresh,
disconnected device requires an already installed or bundled model.

[Whisper.cpp](https://github.com/ggml-org/whisper.cpp#memory-usage)
offers a common engine for native Apple builds and the browser. The
unquantised base model occupies about 142 MiB on disk. The model and
runtime must travel with an offline installation or be supplied as local
files. The current [CLI adapter](../../../internal/transcribe/whispercpp.go)
launches a separate program. A mobile app needs an in-process library.
Start with transcription after recording so inference cannot disrupt
capture. A live transcript is a separate performance target.

Request [time-coded text](https://developer.apple.com/documentation/speech/speechtranscriber/resultattributeoption/audiotimerange)
and keep provisional text separate from
[final results](https://developer.apple.com/documentation/speech/speechmoduleresult/isfinal).
Match each [audio range](https://developer.apple.com/documentation/speech/speechmoduleresult/range)
to the recording clock. Verify drift after pauses and audio-route changes.

For suggested findings, Apple's on-device
[SystemLanguageModel](https://developer.apple.com/documentation/foundationmodels/systemlanguagemodel)
exposes availability, supported languages and context size.
[Device and regional eligibility](https://support.apple.com/en-us/121115)
vary. Keep recording, manual review and report generation available
independently. Limit each request to a bounded evidence window, validate
its citations and require a human decision. A disconnected test with the
model unavailable must never select a remote provider.

Speech recognition produces timed text. The [report renderer](../../../internal/report/report.go)
works without a language model. The [analysis request](../../../internal/analyze/emit.go)
currently contains the entire timeline and expects a separate model runner.
For on-device analysis, use short overlapping excerpts with stable evidence
IDs, combine repeated suggestions and apply the existing
[validation rules](../../../internal/analyze/validate.go). Keep suggestions
unverified until the reviewer decides. A local-only setting excludes
[server inference](https://developer.apple.com/documentation/foundationmodels/adding-server-side-intelligence-with-private-cloud-compute).

### Data custody

Local inference and local storage are separate decisions. Keep recordings
in an app-owned library and make sharing explicit. Apple's
[backup guidance](https://developer.apple.com/documentation/foundation/optimizing-your-app-s-data-for-icloud-backup)
explains that device backups can contain app data and that exclusion flags
provide guidance only. A claim that recordings never leave the device
requires a separate policy for backups, exports and user-selected destinations.

## First decision test

Use the oldest supported iPhone, a representative iPad and a Mac. Start
with the sample and a 30-minute consented or synthetic recording that
contains known phrases and timed clicks. Run the same trial in Safari,
as a Home Screen app and in a native build. Verify the following before
treating the browser as a replacement for the recorder.

1. Disconnect before launch with assets present, then repeat with assets
   missing. Check that the user can tell what is available and that no
   part of the recording or transcript is sent away for processing.
2. Switch apps, interrupt audio and stop capture from the system controls.
   Verify every known marker or identify each gap in the timeline. Test
   suspension separately from an active recording.
3. Compare recognition errors, timing drift, elapsed processing time, peak
   memory and battery use on the same input. Confirm that the last word
   and final event survive.
4. Interrupt transcription and reopen the session. Check that the original
   media remains playable, work resumes, the exported session opens in the
   CLI and earlier review decisions survive.
