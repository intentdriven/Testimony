package transcribe

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/intentdriven/Testimony/internal/session"
	tailbuffer "github.com/intentdriven/Testimony/internal/tail"
)

// audioExts are the accepted voice-recording containers: QuickTime outputs
// and plain WAV. Everything is normalised through ffmpeg regardless.
var audioExts = map[string]bool{".m4a": true, ".mov": true, ".wav": true}

// CheckAudioExt validates an explicit -audio value's extension without
// touching the filesystem, so the CLI can refuse it at exit 2 — the
// CheckEngine/CheckDevice/CheckVAD pattern — before detectEngine and offset
// resolution spend any work on a path whisperx/whisper.cpp were never going
// to accept. checkExternalAudio calls this too (and adds the stat/regular-file
// check, which does need the filesystem), so the extension rule keeps one home.
func CheckAudioExt(in string) error {
	ext := strings.ToLower(filepath.Ext(in))
	if !audioExts[ext] {
		return fmt.Errorf("unsupported audio format %q: expected .m4a, .mov, or .wav", ext)
	}
	return nil
}

// checkExternalAudio validates the operator-named recording before anything
// opens it. It lives apart from convertAudio because the conversion is no longer
// the first thing to touch the path: transcribe.Run resolves the audio→session
// offset first (so a refused run cannot destroy the session's audio.wav), and
// that derivation hands the same path to an ffprobe subprocess. Both subprocesses
// open without O_NONBLOCK, so a FIFO at -audio blocks their open(2) for ever and
// hangs the command; and ffprobe is a media parser, so pointing it at a file
// whose container the pipeline does not even accept widens its exposure for
// nothing. Run calls this on the external branch and convertAudio calls it again,
// so the guard keeps one home and neither entry point is unguarded.
//
// os.Stat resolves a symlink, so an operator pointing -audio at a symlinked
// recording is fine; what must be refused is a non-regular target.
func checkExternalAudio(in string) error {
	if err := CheckAudioExt(in); err != nil {
		return err
	}
	fi, err := os.Stat(in)
	if err != nil {
		return fmt.Errorf("audio file: %w", err)
	}
	return checkRecording(in, fi)
}

// convertAudio produces the canonical ASR input (16 kHz mono PCM WAV) from
// the original recording via an ffmpeg subprocess.
func convertAudio(in, out string) error {
	if err := checkExternalAudio(in); err != nil {
		return err
	}
	if _, err := session.CheckOutput(out); err != nil {
		return err
	}
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		return fmt.Errorf("ffmpeg not found on PATH (needed to convert your recording to %s). Choose local if offered by the Testimony installer or run brew install ffmpeg with Homebrew", session.AudioFile)
	}
	// Convert into a temp file beside out, then rename over out only on success (see
	// atomicConvert), so an interrupted or crashed ffmpeg (Ctrl+C, SIGKILL, ENOSPC)
	// never leaves a partial audio.wav that a later bare `transcribe` would silently
	// treat as the whole recording.
	return atomicConvert(out, func(tmpPath string) error {
		return convertRunner(ffmpeg, in, tmpPath)
	})
}

// mediaPath keeps local names like -draft.wav or 10:30.m4a from being
// parsed as options or URLs. Do not clean user paths across symlinks.
func mediaPath(path string) string {
	first, _, _ := strings.Cut(path, "/")
	if strings.HasPrefix(first, "-") || strings.Contains(first, ":") {
		return "./" + path
	}
	return path
}

// convertRunner runs the actual ffmpeg conversion into the temp path. A var
// only so a hermetic test can stand in for ffmpeg and pin the atomicConvert
// wiring at the call site — a real ffmpeg failure on a bad input aborts before
// it ever creates the output, so no integration case can observe whether the
// producer was pointed at the temp or at out itself. Production never
// reassigns it.
var convertRunner = func(ffmpeg, in, tmpPath string) error {
	// FFmpeg can otherwise report success for just the playable prefix
	// of a damaged recording, or for a WAV header with no audio samples.
	cmd := exec.Command(ffmpeg, "-y", "-xerror", "-abort_on", "empty_output",
		"-i", mediaPath(in), "-ac", "1", "-ar", "16000", "-c:a", "pcm_s16le", mediaPath(tmpPath))
	// A bounded tail instead of CombinedOutput: a crafted or damaged container
	// makes ffmpeg warn per packet, so its chatter is attacker-scalable, and
	// only tail(≤800 bytes) is ever read — and only on error (see sink.go).
	var sink tailbuffer.Buffer
	cmd.Stdout = &sink
	cmd.Stderr = &sink
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ffmpeg: %w\n%s", err, tail(sink.Bytes()))
	}
	return nil
}

// atomicConvert runs a producer that writes the converted audio to a temp file beside
// out, then renames it over out only if the producer succeeded. If the producer
// returns an error — including one raised after it has already written a partial temp,
// as a signalled or ENOSPC-hit ffmpeg does — out is left untouched and the temp is
// removed, so a failed conversion never leaves a truncated file that a later run would
// mistake for the whole recording. The temp shares out's directory so the rename stays
// on one filesystem and is atomic. The producer receives the temp path.
func atomicConvert(out string, produce func(tmpPath string) error) error {
	// A rename over an EXISTING out (session.CheckOutput already refused a symlink
	// or other non-regular target, so a Lstat hit here is a regular file) must
	// preserve that file's own mode: a direct ffmpeg write reopens an existing
	// path with O_TRUNC, which open(2) honours by leaving the current mode
	// alone (the mode argument is only consulted when O_CREAT actually
	// creates the file), so the rename path has to match it rather than
	// reapply the umask-masked default below.
	// Without this, re-running `transcribe -audio` over a session whose
	// audio.wav an operator had deliberately chmod 600'd — or one copied from
	// a machine with a different umask — silently widens (or narrows) that
	// mode instead of leaving it exactly as found, unlike every sibling
	// atomic writer (session.WriteFileAtomicNoFollow's identical guarantee).
	priorPerm, havePrior := os.FileMode(0), false
	if fi, err := os.Lstat(out); err == nil && fi.Mode().IsRegular() {
		priorPerm, havePrior = fi.Mode().Perm(), true
	}
	tmp, err := os.CreateTemp(filepath.Dir(out), ".audio-*.wav")
	if err != nil {
		return fmt.Errorf("audio convert: create temp: %w", err)
	}
	tmpPath := tmp.Name()
	tmp.Close() // the producer reopens by path; we only needed the reserved name
	defer os.Remove(tmpPath)
	if err := produce(tmpPath); err != nil {
		return err
	}
	// CreateTemp leaves an empty file even if the converter writes nothing.
	fi, err := os.Lstat(tmpPath)
	if err != nil {
		return fmt.Errorf("audio convert: %w", err)
	}
	if err := checkRecording("converted audio", fi); err != nil {
		return err
	}
	finalPerm := priorPerm
	if !havePrior {
		// os.CreateTemp reserves the name at 0600; a direct ffmpeg write onto a
		// path with no prior file would instead have created audio.wav honouring
		// the operator's umask — 0644 for the default 022, but 0600 under a
		// restrictive umask a privacy-conscious operator sets so the microphone
		// recording is not group/world-readable. Restore that umask-masked mode,
		// matching the record-side audio.wav and every sibling artefact (all
		// created through umask-masked opens); a flat 0644 would silently widen
		// this one file past the umask. The brief syscall.Umask(0) probe is safe
		// here — transcribe creates no other file concurrently.
		um := syscall.Umask(0)
		syscall.Umask(um)
		finalPerm = 0o644 &^ os.FileMode(um)
	}
	if err := os.Chmod(tmpPath, finalPerm); err != nil {
		return fmt.Errorf("audio convert: finalise %s: %w", out, err)
	}
	if err := os.Rename(tmpPath, out); err != nil {
		return fmt.Errorf("audio convert: finalise %s: %w", out, err)
	}
	return nil
}

// deriveOffsetFn is the seam resolveOffset calls for offset derivation. A var
// only so a test can stub the ffprobe-gated derivation (the deviceListTimeout
// precedent in record) and exercise resolveOffset's derived-offset magnitude
// bound hermetically; production never reassigns it.
var deriveOffsetFn = deriveOffset

// A stalled metadata lookup must not indefinitely delay conversion.
var metadataProbeTimeout = 15 * time.Second

// deriveOffset reads the original recording's creation time via ffprobe and
// returns creation_epoch_seconds − t0_epoch_seconds. The boolean is false
// whenever ffprobe or the creation_time tag is unavailable — derivation is
// best-effort and never fatal.
func deriveOffset(audio string, t0EpochMS int64) (float64, bool) {
	ffprobe, err := exec.LookPath("ffprobe")
	if err != nil {
		return 0, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), metadataProbeTimeout)
	defer cancel()
	// A large unrelated tag in the full format dump can crowd the
	// creation time out of the bounded response and silently lose sync.
	cmd := exec.CommandContext(ctx, ffprobe, "-v", "quiet", "-print_format", "json",
		"-show_entries", "format_tags=creation_time", mediaPath(audio))
	cmd.WaitDelay = 2 * time.Second // bound pipe draining if a helper inherited stdout
	// The selected tag itself can still be oversized.
	var out headSink
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return 0, false
	}
	raw := out.bytes()
	var probe struct {
		Format struct {
			Tags struct {
				CreationTime string `json:"creation_time"`
			} `json:"tags"`
		} `json:"format"`
	}
	if json.Unmarshal(raw, &probe) != nil {
		return 0, false
	}
	created, ok := parseCreationTime(probe.Format.Tags.CreationTime)
	if !ok {
		return 0, false
	}
	// Subtract on the clock, then divide once. Converting the epochs, or
	// whole and fractional seconds, separately can move a rounding tie.
	delta := created.Sub(time.UnixMilli(t0EpochMS))
	if delta%time.Microsecond == 0 {
		return float64(delta.Microseconds()) / 1e6, true
	}
	return float64(delta) / 1e9, true
}

// parseCreationTime accepts the RFC3339-ish stamps QuickTime/ffmpeg write,
// e.g. "2026-07-17T15:30:00.000000Z"; a zoneless variant is read as UTC.
func parseCreationTime(s string) (time.Time, bool) {
	if s == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}
