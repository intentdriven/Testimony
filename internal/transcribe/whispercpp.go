package transcribe

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// whispercppOutput mirrors the JSON file whisper-cli writes with -oj. Only
// the integer millisecond offsets are used for timing; the human-readable
// "HH:MM:SS,mmm" strings are ignored by design.
type whispercppOutput struct {
	Result struct {
		Language string `json:"language"`
	} `json:"result"`
	// The offsets are pointers so that an absent time stays distinguishable
	// from a genuine 0: a segment of speech at the very start of the recording
	// legitimately carries from 0, so a value-typed field cannot tell the two
	// apart. With one, a segment whose "from" whisper-cli omitted decodes to 0
	// and mapSegments files the utterance at session time 0 — speech planted at
	// the head of the evidence record, minutes from where it was actually said,
	// with nothing on the record to say the engine never placed it. This
	// mirrors the guard timeline.rawInteraction and analyze.rawFinding apply to
	// their own untrusted times.
	Transcription []struct {
		Offsets struct {
			From *int64 `json:"from"` // ms
			To   *int64 `json:"to"`   // ms
		} `json:"offsets"`
		Text string `json:"text"`
	} `json:"transcription"`
}

// CheckWhisperCpp checks the engine and model independently without starting
// a process or triggering a download. Keep local paths out of browser errors.
// A model that cannot recognize the language is not ready, and the error is
// ErrEnglishOnly.
func CheckWhisperCpp(model, language string) (engineReady, modelReady bool, err error) {
	_, _, engineErr := detectEngine(EngineWhisperCpp)
	path, modelErr := resolveModel(model)
	if modelErr == nil {
		modelErr = checkLanguage(EngineWhisperCpp, path, language)
	}
	if engineErr != nil {
		return false, modelErr == nil, engineErr
	}
	if errors.Is(modelErr, ErrEnglishOnly) {
		return true, false, modelErr
	}
	if modelErr != nil {
		return true, false, errors.New("No local model found. Start testimony open with -model and the path to a downloaded ggml model file.")
	}
	return true, true, nil
}

// englishOnlyFile reports whether a ggml model recognizes English alone. The
// file opens with a magic number and the vocabulary size, and whisper.cpp
// treats 51865 or more entries as multilingual. A file name can be changed,
// so it decides nothing. An unreadable or unknown file is left for
// whisper-cli to report.
func englishOnlyFile(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	var header [8]byte
	if _, err := io.ReadFull(f, header[:]); err != nil {
		return false
	}
	return binary.LittleEndian.Uint32(header[:4]) == 0x67676d6c &&
		binary.LittleEndian.Uint32(header[4:]) < 51865
}

// runWhisperCpp transcribes wav with whisper-cli, asking it to write its
// JSON output file (-oj -of) into a temp dir under the session dir, then
// parses that file. Run resolves opts.Model before audio conversion.
func runWhisperCpp(ctx context.Context, bin, wav string, opts Options) ([]segment, error) {
	tmp, err := os.MkdirTemp(opts.SessionDir, "whispercpp-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

	outBase := filepath.Join(tmp, "transcript")
	cmd := exec.CommandContext(ctx, bin,
		"-m", opts.Model,
		"-f", wav,
		"-oj",
		"-of", outBase,
		"--language", opts.Language)
	if ctx.Done() != nil {
		// A browser job can run through a wrapper. Cancel its recognizer
		// too. Direct CLI runs stay in the terminal's process group.
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		cmd.Cancel = func() error {
			p := cmd.Process
			// Signal a group only while the original child still leads it.
			if group, err := syscall.Getpgid(p.Pid); err == nil && group == p.Pid && group > 1 {
				if err := p.Signal(syscall.Signal(0)); err != nil {
					return err
				}
				if err := syscall.Kill(-group, syscall.SIGKILL); err == nil {
					return nil
				}
			}
			return p.Kill()
		}
		// The wrapper may have exited before cancellation, leaving an
		// inherited output pipe open after the process is reaped.
		cmd.WaitDelay = time.Second
	}
	if raw, err := runWithHeartbeat(cmd, opts.Log, whisperCppBinary); err != nil {
		return nil, fmt.Errorf("%s: %w\n%s", whisperCppBinary, err, tail(raw))
	}

	raw, err := readEngineOutput(outBase + ".json")
	if err != nil {
		return nil, fmt.Errorf("%s output: %w", whisperCppBinary, err)
	}
	return parseWhisperCpp(raw)
}

// parseWhisperCpp converts the whisper.cpp JSON into engine-neutral
// segments, using the millisecond offsets.
//
// A segment missing either offset is a hard error rather than a silent
// default, matching parseWhisperX. whisper.cpp emits no word-level timings at
// all, so the segment offsets are the only clock this engine contributes and
// there is nothing left to fall back on: defaulting "from" to 0 relocates the
// speech, and defaulting "to" to "from" yields a zero-length utterance whose
// t1 then shrinks the [t0−window, t1+window] span timeline.EventsNear joins
// interactions over, dropping the very interactions the utterance was about.
// Refusing the run tells the operator their transcript is incomplete, which is
// the one outcome that leaves nothing false on the record.
func parseWhisperCpp(raw []byte) ([]segment, error) {
	var out whispercppOutput
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("parse %s JSON: %w", whisperCppBinary, err)
	}
	segs := make([]segment, 0, len(out.Transcription))
	for i, t := range out.Transcription {
		if t.Offsets.From == nil {
			return nil, fmt.Errorf("%s segment %d is missing offsets.from; cannot place it on the audio clock", whisperCppBinary, i+1)
		}
		if t.Offsets.To == nil {
			return nil, fmt.Errorf("%s segment %d is missing offsets.to; cannot say when the speech stopped", whisperCppBinary, i+1)
		}
		start := float64(*t.Offsets.From) / 1000.0
		end := float64(*t.Offsets.To) / 1000.0
		if !checkSegmentTime(start) {
			return nil, fmt.Errorf("%s segment %d has an implausible offsets.from %dms; an audio-clock time cannot exceed %g seconds in magnitude", whisperCppBinary, i+1, *t.Offsets.From, maxOffsetSeconds)
		}
		if !checkSegmentTime(end) {
			return nil, fmt.Errorf("%s segment %d has an implausible offsets.to %dms; an audio-clock time cannot exceed %g seconds in magnitude", whisperCppBinary, i+1, *t.Offsets.To, maxOffsetSeconds)
		}
		segs = append(segs, segment{
			start: start,
			end:   end,
			text:  t.Text,
		})
	}
	return segs, nil
}

// resolveModel turns the -model value into a ggml model file path: an
// existing file path is used as-is. Only a bare model name gets a cache
// search and download guidance.
// A candidate is accepted only when it is a regular file, not merely a
// non-directory: the resolved path is handed to whisper-cli as -m and opened by
// that subprocess, so a FIFO planted at the -model path (or at one of the
// searched candidates in a shared home) would block whisper-cli's open(2) for
// ever waiting for a writer — the same hang convertAudio, checkPlainOutput, and
// checkSessionAudio refuse at the package's other subprocess-input sites. A
// symlink to a real model still resolves, because os.Stat follows it to the
// regular file underneath.
func resolveModel(model string) (string, error) {
	empty := func(path string) error {
		return fmt.Errorf("whisper.cpp model %s is empty; finish the download or pass a different file via -model", path)
	}
	fi, err := os.Stat(model)
	if err == nil && fi.Mode().IsRegular() {
		if fi.Size() == 0 {
			return "", empty(model)
		}
		return model, nil
	}
	if strings.ContainsRune(model, filepath.Separator) || strings.EqualFold(filepath.Ext(model), ".bin") {
		if err != nil {
			return "", fmt.Errorf("whisper.cpp -model file: %w", err)
		}
		return "", fmt.Errorf("whisper.cpp -model %s is not a regular file", model)
	}
	name := "ggml-" + model + ".bin"
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("whisper.cpp model %q: not a file, and no home directory to search for %s", model, name)
	}
	candidates := []string{
		filepath.Join(home, ".cache", "whisper.cpp", name),
		filepath.Join(home, ".cache", "whisper", name),
		filepath.Join(home, ".local", "share", "whisper.cpp", name),
		filepath.Join(home, "models", name),
	}
	var emptyPath string
	for _, c := range candidates {
		if fi, err := os.Stat(c); err == nil && fi.Mode().IsRegular() {
			if fi.Size() == 0 {
				emptyPath = c
				continue
			}
			return c, nil
		}
	}
	if emptyPath != "" {
		return "", empty(emptyPath)
	}
	// A cached file can have any name. Only interpolate a simple model
	// identifier into a shell command someone may copy from the terminal.
	if model == "" || len(model) > 128 || strings.IndexFunc(model, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' || r == '_')
	}) >= 0 {
		return "", fmt.Errorf("whisper.cpp model %.128q not found. Pass an existing ggml file path via -model", model)
	}
	return "", fmt.Errorf("whisper.cpp model %q not found: not a file path, and %s is absent from ~/.cache/whisper.cpp, ~/.cache/whisper, ~/.local/share/whisper.cpp, and ~/models — download it, e.g.\n%s\nor pass an existing ggml file path via -model", model, name, modelDownload(name))
}

// Stage the transfer alongside the final file so an interrupted command
// cannot make a partial model look ready. Only fixed releases have a
// pinned checksum. A custom model still requires a successful transfer.
func modelDownload(name string) string {
	var sum string
	switch name {
	case "ggml-large-v3-turbo.bin":
		sum = "1fc70f774d38eb169993ac391eea357ef47c88757ef72ee5943879b7e8e2bc69"
	case "ggml-tiny.en.bin":
		sum = "921e4cf8686fdd993dcd081a5da5b6c365bfde1162e72b08d75ac75289920b1f"
	}
	var verifier, check string
	if sum != "" {
		verifier = `  if command -v shasum >/dev/null 2>&1; then
    verify() { shasum -a 256 -c -; }
  elif command -v sha256sum >/dev/null 2>&1; then
    verify() { sha256sum -c -; }
  else
    echo "Install shasum or sha256sum first." >&2
    exit 1
  fi
`
		check = `  echo "` + sum + `  $tmp" | verify &&
`
	}
	return fmt.Sprintf(`mkdir -p "$HOME/.cache/whisper.cpp" && (
  cd "$HOME/.cache/whisper.cpp" || exit 1
  name=%s
  if [ -e "$name" ] || [ -L "$name" ]; then
    echo "File exists. Check it or move it aside first." >&2
    exit 1
  fi
%s  tmp=$(mktemp .model.XXXXXX) || exit 1
  trap 'rm -f "$tmp"' EXIT
  curl -fL --create-dirs -o "$tmp" "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/$name" &&
  test -s "$tmp" &&
%s  ln "$tmp" "$name"
)`, name, verifier, check)
}
