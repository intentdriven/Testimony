# Local interface checks, 28 December 2026

## Scope

The test environment is macOS on arm64 with Go 1.26.10. Test data consists
of the embedded sample, a simulated microphone, synthetic speech and
generated interaction logs. The local browser and command run on the same
machine. No participant recordings enter these checks.

## Reproducible checks

| Scenario | Evidence |
| --- | --- |
| Opening the library with and without an automatic browser | `TestUILaunch` uses a substitute opener and checks the published address against live responses. |
| A sample requires no tools | `TestOpenOfflineSample` clears the tool path, opens 20 entries and checks the five findings and report. |
| An existing or active session | `TestOpenAndMergeExistingCLISession` checks the capture lock. `TestTranscribeAudioAfterEmptyCLIMerge` exercises an empty timeline. |
| Interrupted recognition and conflicting evidence | `TestStopTranscription` and `TestTranscriptionKeepsExistingEvidenceOnFailure` check that a failed run preserves the recording and earlier timeline. |
| Review from multiple tabs | `TestReviewCurrentEvidence` checks the revision and appended decisions. The three `TestDelayed` cases hold up delivery to one tab while a second tab reads or uses the result. |
| A server interruption during save | The browser suite compares a downloaded recovery WAV with the recording after a successful save. It also compares reimported WAV bytes and checks stereo conversion. |
| Playback and review | The browser suite checks an exact quote on a different page from the finding time, simultaneous rows across pages, delayed metadata, speaker labels and keyboard focus. |
| Unavailable library or missing model | A 320-pixel browser recovers through **Try again**, shows setup instructions and opens the sample. The other browser cases use a stand-in recogniser. |

The [verification guide](../brief/06-delivery/02-verification.md) lists
the normal suite and the explicit browser check.

## Local speech trial

The temporary whisper.cpp v1.9.6 executable and `tiny.en` model operate
from disk. One short trial puts speech at 0.75 s and a click at 2.25 s.
The 30-minute trial repeats a spoken task every ten seconds and includes
181 interaction events. Cancelling during recognition leaves the saved
audio and event timeline byte-identical. A full run takes 118 seconds,
produces 180 segments and retains the last event at 1,799.8 seconds.
The browser export matches the CLI report byte for byte on this trial
and on a reviewed sample.

The recogniser renders “I expected a report” as “I expect it a report”.
The repeated utterance measures throughput and preservation of events.
It gives no estimate of recognition accuracy for participant speech.

## Measurements

- A 30-minute, 57,600,044-byte WAV uses the native Testimony recording
  format. Five pairs of fresh browser profiles alternate the order of the
  standard browser decoder and direct import. Median elapsed time from
  import to the saved session is 1,888 ms with the decoder and 160 ms
  with direct import. The check samples completion every 20 ms. The
  explicit JavaScript buffer read falls from the whole file to the 44-byte
  header. The browser still transfers the samples to the local process.
- A 30,000-event timeline produces 30,000 visible canvas ticks. Waiting
  for a non-zero canvas width removes another 30,000 draws on a zero-width
  canvas. Searching for one event and selecting it seeks to 2,980.6 s.
- With 30,000 extra events in a 3,652,797-byte timeline, nine alternating
  decisions on a sample finding have a median local handler and JSON
  processing time of 55.75 ms with a full session reload and 0.25 ms with
  a findings-only response. Mean response sizes are 3,654,453 and 1,202
  bytes respectively. The timings exclude browser rendering.

## Test limits

One parallel real-model trial exceeds the fixture's five-second overall
deadline. An instrumented isolated run and the sequential real-model
suite pass. A narrow-screen run also encounters a media error when
seeking to the end of a recording at metadata load. The regression
checks the requested media times as well as the visible selection.
Physical microphones, device suspension, Safari and mobile hardware are
outside this run. Other release targets receive compile checks.

## Parallel speech timings

Two independent browser profiles run in parallel with the same
limit and phase measurements. The desktop saves at 50 ms, shows speech
at 422 ms and aligns playback at 424 ms. The narrow display saves at
51 ms and shows speech and aligned playback at 356 ms. The respective
browser request durations for recognition are 368 ms and 297 ms. Neither
measurement accounts for the missed deadline. The [timing investigation](../specs/open/spc-2612281541275722-local-speech-timing.md)
remains open.
