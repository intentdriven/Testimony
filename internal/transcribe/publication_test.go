package transcribe

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
)

func TestNewTranscriptChecksUnmergedEventsBeforeRecognition(t *testing.T) {
	fakeTools(t)
	dir, _ := seedSession(t, session.Manifest{Session: "s", T0EpochMS: 1000})
	file := filepath.Join(dir, session.InteractionsFile)
	if err := os.WriteFile(file, []byte(`{"kind":"click"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(t.TempDir(), "started")
	t.Setenv("TEST_STARTED", marker)
	const recognizer = `#!/bin/sh
: > "$TEST_STARTED"
printf '%s' '{"transcription":[{"offsets":{"from":0,"to":500},"text":"Save"}]}' > "$7.json"
`
	if err := os.WriteFile(filepath.Join(os.Getenv("PATH"), whisperCppBinary), []byte(recognizer), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := NewTranscript(context.Background(), dir, "testdata/whispercpp.json", "en")
	if err == nil || !strings.Contains(err.Error(), session.InteractionsFile) {
		t.Fatalf("expected malformed interactions error, got %v", err)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Error("started recognition before checking the existing interaction clock")
	}

	// With valid interactions the next obstacle may be the output itself.
	if err := os.WriteFile(file, []byte(`{"t":1200,"kind":"click"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := timeline.Merge(dir); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, session.TimelineFile)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0400); err != nil {
		t.Fatal(err)
	}
	_, err = NewTranscript(context.Background(), dir, "testdata/whispercpp.json", "en")
	if err == nil || !strings.Contains(err.Error(), session.TimelineFile) {
		t.Fatalf("expected read-only timeline error, got %v", err)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Error("ran the recognizer with a read-only timeline")
	}
	if after, err := os.ReadFile(path); err != nil || string(after) != string(before) {
		t.Error("changed a read-only timeline")
	}
}

func TestNewTranscriptCancelsWrappedRecognizer(t *testing.T) {
	fakeTools(t)
	dir, wav := seedSession(t, session.Manifest{Session: "s"})
	started := filepath.Join(t.TempDir(), "started")
	t.Setenv("TEST_STARTED", started)
	// The wrapper waits for a recognizer that inherits its output pipes.
	const wrapper = `#!/bin/sh
/bin/sleep 4 &
: > "$TEST_STARTED"
wait
`
	bin := filepath.Join(os.Getenv("PATH"), whisperCppBinary)
	if err := os.WriteFile(bin, []byte(wrapper), 0o755); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := NewTranscript(ctx, dir, "testdata/whispercpp.json", "en")
		done <- err
	}()
	for {
		if _, err := os.Stat(started); err == nil {
			break
		}
		select {
		case err := <-done:
			t.Fatalf("recognizer did not start: %v", err)
		case <-time.After(time.Millisecond):
		}
	}
	start := time.Now()
	cancel()
	if err := <-done; err == nil || time.Since(start) > time.Second {
		t.Errorf("wrapped recognizer stopped after %v: %v", time.Since(start), err)
	}
	if b, err := os.ReadFile(wav); err != nil || string(b) != recordOriginAudio {
		t.Errorf("original recording changed: %q (%v)", b, err)
	}
	if _, err := os.Stat(filepath.Join(dir, session.TranscriptFile)); !os.IsNotExist(err) {
		t.Errorf("canceled transcription left a transcript: %v", err)
	}
}

func TestFailedTranscriptionPreservesEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, engine, script, want string
		inPlace, priorOffset       bool
	}{
		{"engine failure", EngineWhisperX, "exit 1", "exit status 1", false, false},
		{"empty output", EngineWhisperX, `printf '%s' '{"segments":[]}' > "$last/audio.json"`, "no utterances", false, true},
		{"invalid output", EngineWhisperX, `printf '%s' '{"segments":[{}]}' > "$last/audio.json"`, "missing start", false, true},
		{"correction", EngineWhisperX, "exit 1", "exit status 1", true, true},
		{"whisper.cpp failure", EngineWhisperCpp, "exit 1", "exit status 1", false, true},
		{"linked whisper.cpp output", EngineWhisperCpp, `/bin/ln -s "$4" "$7.json"`, "symlink", true, false},
		{"linked whisperx output", EngineWhisperX, `/bin/ln -s "$1" "$last/audio.json"`, "symlink", true, false},
		{"oversized whisper.cpp output", EngineWhisperCpp, `printf x | /bin/dd of="$7.json" bs=1 seek=67108864`, "exceeds", true, false},
		{"transcript write", EngineWhisperX, "", "transcript.jsonl", false, true},
		{"correction write", EngineWhisperX, "", "transcript.jsonl", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fakeTools(t)
			stubConvert(t)
			dir, wav := seedSession(t, session.Manifest{Session: "s", T0EpochMS: 1_700_000_000_000})
			offset := filepath.Join(dir, session.AudioOffsetFile)
			transcript := filepath.Join(dir, session.TranscriptFile)
			const prior = "{\"offset_seconds\":3}\n"
			if tc.priorOffset {
				if err := os.WriteFile(offset, []byte(prior), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if tc.script == "" {
				if err := os.Mkdir(transcript, 0o700); err != nil {
					t.Fatal(err)
				}
			} else {
				bin := "whisperx"
				if tc.engine == EngineWhisperCpp {
					bin = whisperCppBinary
				}
				script := "#!/bin/sh\nfor last; do :; done\n" + tc.script + "\n"
				if err := os.WriteFile(filepath.Join(os.Getenv("PATH"), bin), []byte(script), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(transcript, []byte("prior transcript\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			opts := Options{SessionDir: dir, Engine: tc.engine, Model: "testdata/whispercpp.json", Offset: 17, OffsetSet: true, Log: io.Discard}
			if !tc.inPlace {
				opts.Audio = externalRecording(t)
			}
			if _, err := Run(opts); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
			if b, err := os.ReadFile(wav); err != nil || string(b) != recordOriginAudio {
				t.Errorf("original recording changed: %q (%v)", b, err)
			}
			if tc.priorOffset {
				if b, err := os.ReadFile(offset); err != nil || string(b) != prior {
					t.Errorf("old offset changed: %q (%v)", b, err)
				}
			} else if _, err := os.Lstat(offset); !os.IsNotExist(err) {
				t.Errorf("unexpected offset sidecar: %v", err)
			}
			if tc.script != "" {
				if b, err := os.ReadFile(transcript); err != nil || string(b) != "prior transcript\n" {
					t.Errorf("old transcript changed: %q (%v)", b, err)
				}
			}
			if temps, _ := filepath.Glob(filepath.Join(dir, ".*")); len(temps) > 0 {
				t.Errorf("temporary files left behind: %v", temps)
			}
		})
	}
}

func TestExternalRecordingPublishedAfterEngineSuccess(t *testing.T) {
	for _, engine := range []string{EngineWhisperX, EngineWhisperCpp} {
		t.Run(engine, func(t *testing.T) {
			fakeTools(t)
			stubConvert(t)
			dir, wav := seedSession(t, session.Manifest{Session: "s", T0EpochMS: 1_700_000_000_000})
			t.Setenv("ORIGINAL_WAV", wav)
			bin, args := "whisperx", `in=$1
for last; do :; done
out="$last/audio.json"
result='{"segments":[{"start":1,"end":2,"text":"Alice speaks."}]}'`
			if engine == EngineWhisperCpp {
				bin, args = whisperCppBinary, `in=$4
out="$7.json"
result='{"transcription":[{"offsets":{"from":1000,"to":2000},"text":"Alice speaks."}]}'`
			}
			script := "#!/bin/sh\n" + args + `
read -r current < "$ORIGINAL_WAV"
read -r input < "$in"
test "$current" = "RIFF record-origin capture" || exit 1
test "$input" = "RIFF converted external recording" || exit 2
printf '%s' "$result" > "$out"
`
			if err := os.WriteFile(filepath.Join(os.Getenv("PATH"), bin), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			names := []string{session.AudioFile, session.AudioOffsetFile, session.TranscriptFile}
			for _, name := range names {
				path := filepath.Join(dir, name)
				if name != session.AudioFile {
					if err := os.WriteFile(path, []byte("prior"), 0o600); err != nil {
						t.Fatal(err)
					}
				}
				if err := os.Chmod(path, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			opts := Options{SessionDir: dir, Engine: engine, Audio: externalRecording(t), Model: "testdata/whispercpp.json", Offset: 4, OffsetSet: true, Log: io.Discard}
			if n, err := Run(opts); err != nil || n != 1 {
				t.Fatalf("Run = %d, %v", n, err)
			}
			if b, err := os.ReadFile(wav); err != nil || string(b) != "RIFF converted external recording" {
				t.Errorf("audio = %q, %v", b, err)
			}
			if off, _, ok, err := readOffsetSidecar(dir); err != nil || !ok || off != 4 {
				t.Errorf("offset = %v, %v, %v", off, ok, err)
			}
			utts, err := session.ReadJSONL[timeline.Utterance](filepath.Join(dir, session.TranscriptFile))
			if err != nil || len(utts) != 1 || utts[0].T0 != 5 {
				t.Errorf("utterances = %v, %v", utts, err)
			}
			for _, name := range names {
				if fi, err := os.Stat(filepath.Join(dir, name)); err != nil || fi.Mode().Perm() != 0o600 {
					t.Errorf("%s lost original mode: %v, %v", name, fi, err)
				}
			}
			if temps, _ := filepath.Glob(filepath.Join(dir, ".*")); len(temps) > 0 {
				t.Errorf("temporary files left behind: %v", temps)
			}
		})
	}
}

func TestTranscriptionChecksCombinedTimeline(t *testing.T) {
	fakeTools(t)
	stubConvert(t)
	const t0 = 1_700_000_000_000
	dir, wav := seedSession(t, session.Manifest{Session: "s", T0EpochMS: t0})
	// Each source fits separately. Four events leave only four bytes for speech.
	event := timeline.Interaction{T: t0, Kind: "click", Text: "x"}
	n, err := session.EncodedLen(timeline.EventEntry(event, t0))
	if err != nil {
		t.Fatal(err)
	}
	event.Text = strings.Repeat("x", session.MaxJSONLLine-n)
	if err := session.WriteJSONL(filepath.Join(dir, session.InteractionsFile), []timeline.Interaction{event, event, event, event}); err != nil {
		t.Fatal(err)
	}
	_, err = Run(Options{SessionDir: dir, Engine: EngineWhisperX, Audio: externalRecording(t), OffsetSet: true, Log: io.Discard})
	if err == nil || !strings.Contains(err.Error(), session.TimelineFile) {
		t.Errorf("want merged timeline size refusal, got %v", err)
	}
	if b, err := os.ReadFile(wav); err != nil || string(b) != recordOriginAudio {
		t.Errorf("original recording changed: %q (%v)", b, err)
	}
	for _, name := range []string{session.TranscriptFile, session.AudioOffsetFile} {
		if _, err := os.Lstat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Errorf("unexpected %s: %v", name, err)
		}
	}
}

func TestPublishRollsBackOnFinalRenameFailure(t *testing.T) {
	dir, stage := t.TempDir(), t.TempDir()
	transcript := filepath.Join(dir, session.TranscriptFile)
	if err := os.WriteFile(transcript, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{session.TranscriptFile, session.AudioOffsetFile} {
		if err := os.WriteFile(filepath.Join(stage, name), []byte("replacement"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// No staged audio exists. Its final rename fails after both metadata writes.
	if err := session.Publish(dir, stage, session.TranscriptFile, session.AudioOffsetFile, session.AudioFile); err == nil || !strings.Contains(err.Error(), session.AudioFile) {
		t.Fatalf("expected failed audio rename, got %v", err)
	}
	if got, err := os.ReadFile(transcript); err != nil || string(got) != "original" {
		t.Errorf("transcript after rollback = %q, %v", got, err)
	}
	if _, err := os.Lstat(filepath.Join(dir, session.AudioOffsetFile)); !os.IsNotExist(err) {
		t.Errorf("new offset survived rollback: %v", err)
	}
}

func TestExternalRecordingChecksDestinationsBeforeProbing(t *testing.T) {
	fakeTools(t)
	original := deriveOffsetFn
	t.Cleanup(func() { deriveOffsetFn = original })
	for _, name := range []string{session.AudioFile, session.AudioOffsetFile, session.TranscriptFile} {
		t.Run(name, func(t *testing.T) {
			dir, _ := seedSession(t, session.Manifest{Session: "s", T0EpochMS: 1_700_000_000_000})
			path := filepath.Join(dir, name)
			if err := os.WriteFile(path, []byte("original"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(path, 0o444); err != nil {
				t.Fatal(err)
			}
			deriveOffsetFn = func(string, int64) (float64, bool) {
				t.Error("probed a recording that cannot be published")
				return 0, false
			}
			_, err := Run(Options{SessionDir: dir, Audio: externalRecording(t), Engine: EngineWhisperX, Log: io.Discard})
			if err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("want refusal naming %s, got %v", name, err)
			}
		})
	}
}

func TestStagedTranscriptionRespectsReadOnlyTranscript(t *testing.T) {
	for _, variant := range []string{"external", "correction", "capture"} {
		t.Run(variant, func(t *testing.T) {
			fakeTools(t)
			converted := stubConvert(t)
			ran := filepath.Join(t.TempDir(), "engine-ran")
			t.Setenv("ENGINE_RAN", ran)
			if err := os.WriteFile(filepath.Join(os.Getenv("PATH"), "whisperx"), []byte("#!/bin/sh\n: > \"$ENGINE_RAN\"\nexit 1\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			dir, wav := seedSession(t, session.Manifest{Session: "s", T0EpochMS: 1_700_000_000_000})
			if err := writeOffsetSidecar(dir, 3, "existing"); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, session.TranscriptFile)
			if err := os.WriteFile(path, []byte("original"), 0o444); err != nil {
				t.Fatal(err)
			}
			opts := Options{SessionDir: dir, Engine: EngineWhisperX, Offset: 4, OffsetSet: true, Log: io.Discard}
			if variant == "external" {
				opts.Audio = externalRecording(t)
			} else if variant == "capture" {
				opts.OffsetSet = false
			}
			_, runErr := Run(opts)
			if _, err := os.Stat(ran); !os.IsNotExist(err) || *converted {
				t.Errorf("read-only transcript still ran conversion=%v, recognizer=%v", *converted, err == nil)
			}
			if runErr == nil || !strings.Contains(runErr.Error(), session.TranscriptFile) {
				t.Fatalf("want refusal naming read-only transcript, got %v", runErr)
			}
			if b, err := os.ReadFile(path); err != nil || string(b) != "original" {
				t.Fatalf("transcript = %q, %v", b, err)
			}
			if b, err := os.ReadFile(wav); err != nil || string(b) != recordOriginAudio {
				t.Fatalf("audio = %q, %v", b, err)
			}
			if off, _, ok, err := readOffsetSidecar(dir); err != nil || !ok || off != 3 {
				t.Fatalf("offset = %v, %v, %v", off, ok, err)
			}
		})
	}
}

func TestOverlappingTranscriptionsRefuseSecondWriter(t *testing.T) {
	fakeTools(t)
	dir, _ := seedSession(t, session.Manifest{Session: "s", T0EpochMS: 1_700_000_000_000})
	rerun := Options{SessionDir: dir, Engine: EngineWhisperX, Log: io.Discard}
	old := convertRunner
	t.Cleanup(func() { convertRunner = old })
	overlap := false
	convertRunner = func(_, _, tmp string) error {
		overlap = true
		if _, err := Run(rerun); err == nil || !strings.Contains(err.Error(), "session is busy") {
			t.Errorf("overlapping transcription should refuse before reading the old audio, got %v", err)
		}
		return os.WriteFile(tmp, []byte("RIFF external"), 0o600)
	}
	opts := rerun
	opts.Audio, opts.OffsetSet = externalRecording(t), true
	if _, err := Run(opts); err != nil || !overlap {
		t.Fatalf("external transcription: overlap=%v, err=%v", overlap, err)
	}
	if _, err := Run(rerun); err != nil {
		t.Fatalf("session still busy after publication: %v", err)
	}
}
