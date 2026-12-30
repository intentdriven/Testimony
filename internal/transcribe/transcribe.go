// Package transcribe wraps a local ASR engine (WhisperX or whisper.cpp) to
// turn a session's voice recording into transcript.jsonl — time-aligned
// utterances on the session clock (docs/reference/session-directory.md).
//
// The pipeline: convert the recording to 16 kHz mono audio.wav (ffmpeg),
// run the engine so it writes a machine-readable JSON file, parse that file
// (never its human-readable stdout), shift times by the audio→session
// offset, and write the utterances via session.WriteJSONL. Everything runs
// locally; nothing here touches the network.
package transcribe

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
)

// Engine names accepted by Options.Engine.
const (
	EngineAuto       = "auto"
	EngineWhisperX   = "whisperx"
	EngineWhisperCpp = "whispercpp"
)

// Options configures one transcription run.
type Options struct {
	SessionDir string  // session directory (docs/reference/session-directory.md)
	Audio      string  // original voice recording (.m4a, .mov, or .wav)
	Engine     string  // auto | whisperx | whispercpp
	Model      string  // Whisper model name, or (whispercpp) a ggml file path
	Language   string  // spoken language code, e.g. "en"
	Device     string  // (whisperx) auto | cpu | cuda
	Compute    string  // (whisperx) auto | int8 | float16 | float32 | ...
	VAD        string  // (whisperx) auto | silero | pyannote
	Offset     float64 // audio→session clock offset in seconds
	OffsetSet  bool    // true when -offset was given explicitly
	Log        io.Writer
}

// Engine JSON can include word-level metadata and a second copy of the
// transcript. Leave headroom over the published JSONL file limit.
func readEngineOutput(path string) ([]byte, error) {
	const limit = 64 << 20
	data, err := session.ReadFileNoFollow(path, limit)
	if errors.Is(err, session.ErrFileTooLarge) {
		return nil, fmt.Errorf("recognizer output exceeds %d MiB. Use a shorter recording", limit>>20)
	}
	return data, err
}

// segment is an engine-neutral transcription segment, times on the audio
// clock (seconds from the start of the recording).
type segment struct {
	start, end    float64
	text, speaker string
	words         []timeline.Word // word start times, audio clock
}

// Run performs the full pipeline and returns the number of utterances
// written to transcript.jsonl in the session directory.
func Run(opts Options) (int, error) {
	return run(context.Background(), opts, false)
}

// NewTranscript creates a transcript and its timeline together from saved audio.
// A browser click must never replace existing text or reviewed evidence.
func NewTranscript(ctx context.Context, dir, model, language string) (int, error) {
	return run(ctx, Options{SessionDir: dir, Engine: EngineWhisperCpp, Model: model, Language: language, Log: io.Discard}, true)
}

// ErrExistingEvidence means the session already has a transcript or findings.
var ErrExistingEvidence = errors.New("this session already contains evidence that a new transcription would replace")

// ErrTranscriptOutput identifies a blocked transcript destination before recognition.
var ErrTranscriptOutput = errors.New("write transcript")

// ErrEnglishOnly means the chosen model cannot recognize the chosen language.
var ErrEnglishOnly = errors.New("English only")

// checkLanguage refuses an English-only model for any other language. Both
// engines switch such a run to English and exit 0, which would put words the
// participant never said into the evidence. Automatic detection is refused
// too, because these models cannot detect a language.
func checkLanguage(engine, model, language string) error {
	if l := strings.TrimSpace(language); strings.EqualFold(l, "en") || strings.EqualFold(l, "english") {
		return nil
	}
	english := strings.HasSuffix(model, ".en")
	if engine == EngineWhisperCpp {
		english = englishOnlyFile(model)
	}
	if !english {
		return nil
	}
	return fmt.Errorf("the speech model %q recognizes %w, and the chosen language is %q. Use a multilingual model such as -model large-v3-turbo, or pass -language en for English speech",
		filepath.Base(model), ErrEnglishOnly, language)
}

func run(ctx context.Context, opts Options, newOnly bool) (int, error) {
	// Default the log sink as record.Run does, so a caller that leaves Log nil
	// gets progress on stderr instead of a panic at the first status line.
	if opts.Log == nil {
		opts.Log = os.Stderr
	}
	man, err := session.LoadManifest(opts.SessionDir)
	if err != nil {
		return 0, err
	}
	lock, err := session.LockPipeline(opts.SessionDir)
	if err != nil {
		return 0, err
	}
	defer lock.Close()
	if newOnly {
		for _, file := range []string{session.TranscriptFile, session.FindingsFile} {
			if _, err := os.Lstat(filepath.Join(opts.SessionDir, file)); !errors.Is(err, os.ErrNotExist) {
				return 0, ErrExistingEvidence
			}
		}
	}

	// -audio is optional. When omitted — or when it points at the session's own
	// audio.wav — the canonical 16 kHz mono capture already in the session is
	// used in place (record writes exactly this), so no conversion runs and
	// ffmpeg never rewrites a file onto itself. Otherwise the external recording
	// is converted into audio.wav.
	wav := filepath.Join(opts.SessionDir, session.AudioFile)
	external := opts.Audio != "" && !sameFile(opts.Audio, wav)
	if external {
		// Refuse an unusable -audio before anything opens it. The offset derivation
		// below probes this path with ffprobe, whose open(2) on a FIFO never returns,
		// so this guard has to fire ahead of it rather than waiting for convertAudio.
		if err := checkExternalAudio(opts.Audio); err != nil {
			return 0, err
		}
	} else if err := checkSessionAudio(wav, opts.SessionDir); err != nil {
		return 0, err
	}

	// Check the recording and destination before sending the operator to
	// install a recognizer or spending time on conversion and inference.
	// Publication rechecks the destination if it changes during the run.
	if _, err := session.CheckOutput(filepath.Join(opts.SessionDir, session.TranscriptFile)); err != nil {
		return 0, fmt.Errorf("%w: %w", ErrTranscriptOutput, err)
	}
	if newOnly {
		// The browser publishes a matching timeline in the same operation.
		if err := timeline.CheckDestination(opts.SessionDir); err != nil {
			return 0, err
		}
	}

	// An external recording's audio.wav is NOT captured at t0, and disk bytes
	// cannot distinguish it from a record-origin audio.wav. Persist the offset
	// beside audio.wav so a later bare `transcribe` (a re-run with a different
	// model, reusing audio.wav) reads it back instead of silently assuming 0 and
	// shifting every utterance by the forgotten offset. record-origin audio.wav
	// writes no sidecar and correctly defaults to 0.
	//
	// An explicit -offset on the in-place path rewrites an EXISTING sidecar: that
	// is the operator correcting an offset a previous external run got wrong, and
	// leaving the stale value in place applied the correction to one transcript
	// only, for the next bare re-run to silently resurrect. A session with no
	// sidecar is record-origin and stays that way — inventing one would make every
	// later bare run inherit a one-off flag.
	persist := external
	if !persist && opts.OffsetSet {
		if persist, err = offsetSidecarExists(opts.SessionDir); err != nil {
			return 0, err
		}
	}
	if persist {
		if _, err := session.CheckOutput(filepath.Join(opts.SessionDir, session.AudioOffsetFile)); err != nil {
			return 0, fmt.Errorf("persist audio offset: %w", err)
		}
	}
	if external {
		if _, err := session.CheckOutput(wav); err != nil {
			return 0, err
		}
	}

	engine, bin, err := detectEngine(opts.Engine)
	if err != nil {
		return 0, err
	}
	if engine == EngineWhisperCpp {
		opts.Model, err = resolveModel(opts.Model)
		if err != nil {
			return 0, err
		}
	}
	if err := checkLanguage(engine, opts.Model, opts.Language); err != nil {
		return 0, err
	}
	// Offset derivation depends only on the manifest and original recording.
	// A failed derivation can therefore stop before conversion starts.
	offset, provenance, err := resolveOffset(opts, man, external)
	if err != nil {
		return 0, err
	}

	// Work in a private directory on the session filesystem. ASR sees the
	// canonical basename, while the existing recording stays in place until
	// the transcript and offset are ready for publication.
	dest := opts.SessionDir
	if persist || newOnly {
		dest, err = os.MkdirTemp(opts.SessionDir, ".transcribe-*")
		if err != nil {
			return 0, err
		}
		// Never remove a backup left by an unsuccessful rollback.
		defer os.Remove(dest)
		for _, name := range []string{session.AudioFile, session.AudioOffsetFile, session.TranscriptFile, session.TimelineFile, session.InteractionsFile, session.ManifestFile} {
			defer os.Remove(filepath.Join(dest, name))
		}
		if newOnly {
			if err := stageInputs(opts.SessionDir, dest, man); err != nil {
				if errors.Is(err, session.ErrFileTooLarge) {
					// Only the interactions and timeline are read while staging.
					return 0, fmt.Errorf("%w: %w", session.ErrJSONLFileLimit, err)
				}
				return 0, err
			}
		}
		if external {
			wav = filepath.Join(dest, session.AudioFile)
			if err := convertAudio(opts.Audio, wav); err != nil {
				return 0, err
			}
		}
	}
	fmt.Fprintf(opts.Log, "offset: %s (%s)\n", session.FormatOffset(offset), provenance)

	var segs []segment
	switch engine {
	case EngineWhisperX:
		segs, err = runWhisperX(bin, wav, opts)
	case EngineWhisperCpp:
		segs, err = runWhisperCpp(ctx, bin, wav, opts)
	}
	if err != nil {
		return 0, err
	}

	utts, err := mapSegments(segs, offset)
	if err != nil {
		return 0, err
	}
	if len(utts) == 0 {
		// Keep a prior transcript if the engine yields no usable speech.
		return 0, fmt.Errorf("engine returned no utterances; refusing to overwrite %s", session.TranscriptFile)
	}
	if !newOnly {
		if err := timeline.CheckTranscriptionSize(opts.SessionDir, man, utts); err != nil {
			return 0, err
		}
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if err := session.WriteJSONL(filepath.Join(dest, session.TranscriptFile), utts); err != nil {
		return 0, fmt.Errorf("write transcript: %w", err)
	}
	if newOnly {
		if _, _, err := timeline.Merge(dest); err != nil {
			return 0, err
		}
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if err := session.Publish(opts.SessionDir, dest, session.TranscriptFile, session.TimelineFile); err != nil {
			return 0, fmt.Errorf("publish transcript and timeline: %w", err)
		}
	}
	if persist {
		if err := writeOffsetSidecar(dest, offset, provenance); err != nil {
			return 0, fmt.Errorf("persist audio offset: %w", err)
		}
		names := []string{session.TranscriptFile, session.AudioOffsetFile}
		if external {
			names = append(names, session.AudioFile)
		}
		if err := session.Publish(opts.SessionDir, dest, names...); err != nil {
			return 0, fmt.Errorf("publish transcription: %w", err)
		}
	}
	return len(utts), nil
}

// stageInputs works under the session lock. Only replace an events-only
// timeline if we can reproduce every byte from the retained interactions.
// In particular, a missing transcript is not proof that a timeline lacks speech.
func stageInputs(dir, stage string, m session.Manifest) error {
	if err := session.SaveManifest(stage, m); err != nil {
		return err
	}
	events, err := session.ReadFileNoFollow(filepath.Join(dir, session.InteractionsFile), session.MaxJSONLBytes)
	if err == nil {
		if err := session.WriteFileNoFollow(filepath.Join(stage, session.InteractionsFile), events, 0600); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	before, err := session.ReadFileNoFollow(filepath.Join(dir, session.TimelineFile), session.MaxJSONLBytes)
	if errors.Is(err, os.ErrNotExist) {
		// A CLI capture can reach the library before its first merge.
		// Reject unusable events before spending time on recognition.
		if len(events) != 0 {
			_, _, err := timeline.CheckInputs(stage, m)
			return err
		}
		return nil
	}
	if err != nil {
		return err
	}
	if _, _, err := timeline.Merge(stage); err != nil {
		return err
	}
	rebuilt, err := session.ReadFileNoFollow(filepath.Join(stage, session.TimelineFile), session.MaxJSONLBytes)
	if err != nil {
		return err
	}
	if !bytes.Equal(before, rebuilt) {
		return ErrExistingEvidence
	}
	return nil
}

// checkSessionAudio validates the in-place audio.wav before its path is handed
// to the ASR engine. The engine opens the path itself, so this read never passes
// through session.OpenFileNoFollow's regular-file guard, and mere existence is
// not enough to establish that reading it will terminate: in a session that was
// shared or downloaded rather than recorded here, a FIFO planted at audio.wav
// blocks the engine's read for ever, hanging `testimony transcribe` on a session
// the operator merely received.
//
// os.Lstat, not os.Stat, so a symlink at audio.wav is refused rather than
// resolved. The pre-fix comment reasoned "a symlink redirects writes, and this
// path is only ever read" and waived the refusal — but a symlink at the in-place
// audio.wav redirects the READ too: a received session shipping audio.wav ->
// /some/private/recording.wav makes the engine transcribe that out-of-session
// file into transcript.jsonl, which lives inside the (re-shareable) session
// directory. That is the exact read-side exfil session.OpenFileNoFollowRead
// refuses everywhere else; the in-place audio read was the one exempt path. A
// record-origin or convertAudio-produced audio.wav is always a real regular file,
// never a symlink, so nothing legitimate is refused. (An operator-named -audio
// symlink stays fine: convertAudio still os.Stat-resolves it, because that path
// the operator named themselves rather than received.)
func checkSessionAudio(wav, sessionDir string) error {
	fi, err := os.Lstat(wav)
	if err != nil {
		// Reserve the "no audio.wav, run record first" guidance for a genuinely
		// absent file. A different Stat failure — EACCES on the session directory, a
		// symlink loop (ELOOP), an I/O error — must not be misreported as absence,
		// which would send the operator to re-record a session whose audio exists.
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("no %s in session %s and no -audio given: run `testimony record` first, or pass -audio FILE",
				session.AudioFile, sessionDir)
		}
		return fmt.Errorf("reading %s: %w", wav, err)
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to read %s: it is a symlink", wav)
	}
	return checkRecording(wav, fi)
}

func checkRecording(name string, fi os.FileInfo) error {
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("refusing to read %s: it is not a regular file", name)
	}
	if fi.Size() == 0 {
		return fmt.Errorf("%s is empty; pass a recording with audio via -audio FILE", name)
	}
	return nil
}

// resolveOffset picks the audio→session offset: the explicit -offset flag
// wins; otherwise, for an external recording, the offset is derived from its
// creation time vs manifest t0 when ffprobe makes that cheap; otherwise 0.
// For an in-place session audio.wav there is no creation_time to derive from
// and none is needed — capture starts at t0, so 0 is correct by construction.
// A failed ffprobe derivation is never fatal (default 0), but an unusable t0 on
// the external path is: the manifest t0 is read through Manifest.T0 rather than
// the raw T0EpochMS field, because an absent (0) or negative anchor decodes to a
// value that deriveOffset would subtract from the recording's real epoch-second
// creation time, yielding an offset of roughly the whole Unix epoch (~1.78e9 s)
// that mapSegments then adds to every utterance — writing a transcript.jsonl
// with times about fifty-seven years into the session and returning success,
// silent corruption that reads as evidence. Refusing the run is the only honest
// outcome, so an unusable t0 is surfaced as an error rather than fabricated
// times. t0 is consulted only on this external-derivation path: the -offset flag
// and the in-place audio.wav (captured at t0, offset 0) neither derive from nor
// need an anchor, so a missing t0 must not fail them. The second return value is
// the provenance, for the mandatory stdout report.
func resolveOffset(opts Options, man session.Manifest, external bool) (float64, string, error) {
	if opts.OffsetSet {
		return opts.Offset, "from -offset flag", nil
	}
	if external {
		t0, err := man.T0()
		if err != nil {
			return 0, "", fmt.Errorf("deriving audio offset: %w", err)
		}
		if off, ok := deriveOffsetFn(opts.Audio, t0); ok {
			// A derived offset beyond the session-time magnitude is not a real capture
			// timing — it means the recording's creation_time (attacker-influenceable
			// metadata) or the manifest t0 is bogus. Refuse rather than derive a
			// decades-long shift that mapSegments would bake into every utterance.
			if math.Abs(off) > maxOffsetSeconds {
				return 0, "", fmt.Errorf("derived audio offset %+.2fs exceeds %g in magnitude; the recording's creation_time or the manifest t0 is implausible — pass -offset SECONDS to state it explicitly", off, maxOffsetSeconds)
			}
			return off, "derived: audio creation_time − manifest t0", nil
		}
		return 0, "default 0: audio creation time unavailable", nil
	}
	// In-place: audio.wav is reused. A prior external -audio run persists the
	// offset it derived in a sidecar (see writeOffsetSidecar); honour it so the
	// re-run does not silently drop the offset. A record-origin audio.wav has no
	// sidecar and correctly defaults to 0 (captured at t0).
	if off, provenance, ok, err := readOffsetSidecar(opts.SessionDir); err != nil {
		return 0, "", err
	} else if ok {
		return off, provenance, nil
	}
	return 0, "default 0: session audio.wav captured at t0", nil
}

// offsetSidecar is the persisted audio→session offset written beside audio.wav
// after an external -audio conversion, so a later in-place re-run recovers it.
//
// OffsetSeconds is a pointer so that an absent or null "offset_seconds" stays
// distinguishable from a genuine 0, exactly as timeline.rawUtterance's T0 is:
// a value-typed field would decode a sidecar that omits the key — hand-edited,
// partially rewritten, or produced by another tool — to 0.0 with no error,
// which is precisely the silent-shift-to-0 outcome this sidecar exists to
// prevent (see readOffsetSidecar).
type offsetSidecar struct {
	OffsetSeconds *float64 `json:"offset_seconds"`
	Provenance    string   `json:"provenance,omitempty"`
}

// maxOffsetSidecarBytes caps the sidecar read: a genuine one is well under a
// kilobyte, and the session directory is attacker-authorable, so an oversized
// file is refused rather than buffered.
const maxOffsetSidecarBytes = 64 << 10

// maxOffsetSeconds bounds the audio→session offset, mirroring
// timeline.maxUtteranceSeconds (1e9 s, ~31 years). The offset is added to every
// utterance time, so an offset beyond this alone forces every merged time past the
// magnitude timeline.checkedUtterances refuses — merge would reject the whole
// transcript one command later. Bounding it here, at derivation and at sidecar read,
// fails the run where the bad value enters (a poisoned recording creation_time, or a
// hand-edited sidecar) rather than leaving a transcript.jsonl that only merge rejects,
// so the operator learns which input is wrong.
const maxOffsetSeconds = 1e9

// checkSegmentTime reports whether v is a plausible time on the audio clock:
// finite and within maxOffsetSeconds in magnitude (the same bound every other
// externally-sourced time in this package uses). An ASR engine's segment
// start/end reached mapSegments unbounded at the segment level: round2's
// x*100 silently overflows to +Inf for a segment near 1e307, well below the
// platform's float64 maximum, and a segment between maxOffsetSeconds and
// ~1.8e306 wrote a transcript at exit 0 that merge refused one command
// later — naming transcript.jsonl rather than the engine that produced the
// bad time. Checked at each parser's boundary, alongside its existing
// missing-start/missing-end refusals, so a malformed engine response is
// refused where it enters rather than downstream. mapSegments rounds a word's
// own time through the same round2, so a word carries the identical risk;
// whisperx.go's word loop checks it at its own boundary instead of here,
// since an implausible word is dropped rather than refusing the segment.
func checkSegmentTime(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && math.Abs(v) <= maxOffsetSeconds
}

// CheckOffset validates an explicit -offset value without touching the
// session, so the CLI can refuse an unusable offset as a usage error before
// any work starts — the CheckEngine/CheckAddr pattern. The derived and
// sidecar paths already refuse an offset beyond maxOffsetSeconds where the
// bad value enters (resolveOffset, readOffsetSidecar); the explicit flag was
// the one unbounded entry point. A non-finite flag failed only after the
// conversion (external, at the sidecar persist) or the whole engine run
// (in place, at the transcript write) was already spent, with a bare JSON
// encoding error at the runtime status; a finite but absurd one wrote a
// transcript at exit 0 that merge refuses one command later — naming
// transcript.jsonl rather than the flag — while the external path persisted
// a sidecar readOffsetSidecar itself refuses on the next bare run. No
// genuine offset is refused: a value past ±1e9 seconds already fails every
// downstream reader.
//
// It is the one home for the rule, so `import` validates its own -offset here
// too (cast.Run and the CLI both call it): the cast→session offset obeys the
// same finiteness and magnitude bound for the same reason, and two copies of a
// numeric bound are two places for it to drift. The message therefore names a
// recording→session offset rather than an audio-specific one.
func CheckOffset(v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("-offset must be a finite number of seconds, got %v", v)
	}
	if math.Abs(v) > maxOffsetSeconds {
		return fmt.Errorf("-offset %g exceeds %g seconds in magnitude; no recording→session offset is that large", v, maxOffsetSeconds)
	}
	return nil
}

// SaveAudioOffset records the user-supplied alignment for an imported recording.
func SaveAudioOffset(dir string, seconds float64) error {
	if err := CheckOffset(seconds); err != nil {
		return err
	}
	return writeOffsetSidecar(dir, seconds, "from audio import")
}

// writeOffsetSidecar writes the offset and its provenance atomically.
func writeOffsetSidecar(dir string, offset float64, provenance string) error {
	b, err := json.Marshal(offsetSidecar{OffsetSeconds: &offset, Provenance: provenance})
	if err != nil {
		return err
	}
	return session.WriteFileAtomicNoFollow(filepath.Join(dir, session.AudioOffsetFile), append(b, '\n'), 0o644)
}

// offsetSidecarExists reports whether a sidecar is already present beside
// audio.wav, without parsing it. The caller only needs to know whether this
// session already carries an external-audio offset, and an unusable sidecar
// (malformed, oversized) is precisely the one an explicit -offset repairs — the
// guidance readOffsetSidecar prints says so — so parsing here would refuse the
// repair. os.Lstat, not os.Stat: a symlink planted at the sidecar name must
// count as present, so the rewrite meets session.WriteFileAtomicNoFollow's
// refusal rather than being mistaken for absence and skipped.
func offsetSidecarExists(dir string) (bool, error) {
	if _, err := os.Lstat(filepath.Join(dir, session.AudioOffsetFile)); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// AudioOffset returns the offset used to place playback on the session clock.
// Capture starts at zero unless the session carries an explicit sidecar.
func AudioOffset(dir string) (float64, error) {
	offset, _, _, err := readOffsetSidecar(dir)
	return offset, err
}

// readOffsetSidecar reads the offset sidecar if present. ok is false with no
// error when the file is absent (the record-origin case). A present-but-unusable
// sidecar — unreadable, oversized, malformed, or carrying a non-finite offset —
// is a refuse-with-guidance error rather than a silent fallback to 0: the audio
// is known to be external (only convertAudio writes this file), so guessing 0
// would reintroduce exactly the silent shift the sidecar exists to prevent.
func readOffsetSidecar(dir string) (offset float64, provenance string, ok bool, err error) {
	path := filepath.Join(dir, session.AudioOffsetFile)
	f, err := session.OpenFileNoFollowRead(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, "", false, nil
		}
		return 0, "", false, err
	}
	defer f.Close()

	b, err := io.ReadAll(io.LimitReader(f, maxOffsetSidecarBytes+1))
	if err != nil {
		return 0, "", false, offsetSidecarErr(err)
	}
	if len(b) > maxOffsetSidecarBytes {
		return 0, "", false, offsetSidecarErr(fmt.Errorf("file exceeds %d bytes", maxOffsetSidecarBytes))
	}
	var sc offsetSidecar
	if err := json.Unmarshal(b, &sc); err != nil {
		return 0, "", false, offsetSidecarErr(err)
	}
	// A missing or null "offset_seconds" is unusable, not a genuine 0: guessing
	// 0 here is exactly the silent shift the sidecar exists to prevent (see the
	// offsetSidecar doc comment).
	if sc.OffsetSeconds == nil {
		return 0, "", false, offsetSidecarErr(fmt.Errorf("offset_seconds is missing"))
	}
	offset = *sc.OffsetSeconds
	if math.IsNaN(offset) || math.IsInf(offset, 0) {
		return 0, "", false, offsetSidecarErr(fmt.Errorf("offset_seconds is not a finite number"))
	}
	// Bound the persisted offset the same as the derived one: a hand-edited sidecar
	// carrying an astronomical offset would otherwise shift every re-run's utterance
	// past the magnitude merge accepts, and refusing here names the sidecar as the
	// fault rather than letting merge reject the resulting transcript.
	if math.Abs(offset) > maxOffsetSeconds {
		return 0, "", false, offsetSidecarErr(fmt.Errorf("offset_seconds %+.2fs exceeds %g in magnitude", offset, maxOffsetSeconds))
	}
	return offset, fmt.Sprintf("persisted: audio.wav converted from an external recording (%s)", session.FormatOffset(offset)), true, nil
}

// offsetSidecarErr wraps a sidecar fault in the same refuse-with-guidance
// message, telling the operator how to recover the offset explicitly.
func offsetSidecarErr(cause error) error {
	return fmt.Errorf("%s is present but unusable (%v); re-run with -audio FILE to re-derive the offset, or pass -offset SECONDS",
		session.AudioOffsetFile, cause)
}

// mapSegments converts engine segments to the Utterance schema of
// docs/reference/session-directory.md: sequential utt-NNN IDs, offset applied, times
// rounded to 2 decimal places, whitespace trimmed, empty segments skipped,
// speaker defaulting to "P1" when the engine supplies no diarisation label.
//
// checkSegmentTime already bounds each segment's own start/end/word times to
// maxOffsetSeconds, and CheckOffset bounds the offset the same way — but each
// checks its own value in isolation, so a segment time and an offset that are
// both individually in bounds can still sum past maxOffsetSeconds (e.g. a
// segment near +1e9 combined with a derived or sidecar offset near +1e9,
// neither of which CheckOffset's own call site sees together). mapSegments is
// where the sum is first computed, so it is where that residual case is
// caught — refusing here, at write time, rather than leaving a transcript.jsonl
// that only merge rejects one command later, naming transcript.jsonl rather
// than the true cause.
func mapSegments(segs []segment, offset float64) ([]timeline.Utterance, error) {
	utts := make([]timeline.Utterance, 0, len(segs))
	for _, s := range segs {
		text := strings.TrimSpace(s.text)
		// Presence is decided on the rendered form, not the raw one
		// (session.SafeText): a segment whose text is invisible-only Unicode
		// (Cf) is non-empty raw and survives TrimSpace, which strips only
		// Unicode whitespace, so it would otherwise reach transcript.jsonl
		// and later report.md as an utterance stamped with a real speaker
		// and timestamp but no visible words.
		if strings.TrimSpace(session.SafeText(text)) == "" {
			continue
		}
		speaker := s.speaker
		if strings.TrimSpace(session.SafeText(speaker)) == "" {
			speaker = "P1"
		}
		t0, t1 := round2(s.start, offset), round2(s.end, offset)
		if !checkSegmentTime(t0) || !checkSegmentTime(t1) {
			return nil, fmt.Errorf("segment %q maps to [%+.2fs, %+.2fs] with offset %+.2fs, exceeding %g seconds in magnitude", text, t0, t1, offset, maxOffsetSeconds)
		}
		u := timeline.Utterance{
			ID:      timeline.UtteranceID(len(utts) + 1),
			T0:      t0,
			T1:      max(t0, t1), // match merge's handling of an inverted span
			Speaker: speaker,
			Text:    text,
		}
		for _, w := range s.words {
			word := timeline.Word{W: strings.TrimSpace(w.W), T: round2(w.T, offset)}
			if word.Aligned() {
				if u.Words == nil {
					u.Words = make([]timeline.Word, 0, len(s.words))
				}
				u.Words = append(u.Words, word)
			}
		}
		utts = append(utts, u)
	}
	return utts, nil
}

// Round the shifted time once, keeping decimal ties such as 1.005 exact.
func round2(t, offset float64) float64 {
	if us, ok := timeline.ShiftedMicros(t, offset); ok {
		return math.Round(float64(us)/1e4) / 100
	}
	return math.Round((t+offset)*100) / 100
}

// sameFile reports whether a and b resolve to the same on-disk file, so a
// -audio flag pointing at the session's own audio.wav is treated as the
// in-place case rather than converting the file onto itself.
func sameFile(a, b string) bool {
	fa, err := os.Stat(a)
	if err != nil {
		return false
	}
	fb, err := os.Stat(b)
	if err != nil {
		return false
	}
	return os.SameFile(fa, fb)
}

// tail returns the trailing portion of subprocess output for error messages.
func tail(b []byte) string {
	s := strings.TrimSpace(string(b))
	const max = 800
	if len(s) > max {
		// Advance the cut to the next rune boundary so the tail never opens
		// mid-rune: a split UTF-8 sequence (a non-ASCII path in the engine's
		// output straddling the cut) renders as replacement garbage.
		i := len(s) - max
		for i < len(s) && !utf8.RuneStart(s[i]) {
			i++
		}
		s = "…" + s[i:]
	}
	// The tail is an engine's stderr/stdout, printed straight to the
	// operator's terminal in a wrapping error — a crafted input file's
	// container metadata can reach it before conversion fails. session.SafeText
	// closes the same invisible-Unicode/bidi-reordering gap it closes at every
	// other terminal sink; SafeTextLines keeps the multi-line dump readable
	// rather than collapsing it to one line.
	return session.SafeTextLines(s)
}
