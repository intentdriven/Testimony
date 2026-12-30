package transcribe

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
)

func TestWhisperCppReusesResolvedModel(t *testing.T) {
	fakeTools(t)
	dir, _ := seedSession(t, session.Manifest{Session: "test", T0EpochMS: 1000})
	home := t.TempDir()
	t.Setenv("HOME", home)
	cache := filepath.Join(home, "models")
	if err := os.Mkdir(cache, 0700); err != nil {
		t.Fatal(err)
	}
	model := filepath.Join(cache, "ggml-tiny.bin")
	if err := os.WriteFile(model, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("WANT_MODEL", model)
	script := "#!/bin/sh\n" + `[ "$2" = "$WANT_MODEL" ] || exit 1
printf '%s' '{"transcription":[{"offsets":{"from":0,"to":1000},"text":"Save"}]}' > "$7.json"
`
	if err := os.WriteFile(filepath.Join(os.Getenv("PATH"), whisperCppBinary), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	old := convertRunner
	t.Cleanup(func() { convertRunner = old })
	convertRunner = func(_, _, out string) error {
		// The file still exists. A second cache search would miss it.
		t.Setenv("HOME", t.TempDir())
		return os.WriteFile(out, []byte("converted recording"), 0600)
	}
	n, err := Run(Options{SessionDir: dir, Audio: externalRecording(t), Engine: EngineWhisperCpp, Model: "tiny", OffsetSet: true, Log: io.Discard})
	if err != nil || n != 1 {
		t.Fatalf("expected preflight model to reach engine, n=%d err=%v", n, err)
	}
}

func TestRunDerivesOffsetWithLargeUnrelatedTags(t *testing.T) {
	fakeTools(t)
	stubConvert(t)
	dir, _ := seedSession(t, session.Manifest{Session: "s", T0EpochMS: 1250})
	// The full format response includes a large annotation. A timestamp
	// query can answer without transporting it through the bounded pipe.
	const probe = `#!/bin/sh
printf '{"format":{"tags":{'
case "$*" in
  *-show_format*) printf '"comment":"%01100000d",' 0 ;;
esac
printf '"creation_time":"1970-01-01T00:00:02Z"}}}'
`
	if err := os.WriteFile(filepath.Join(os.Getenv("PATH"), "ffprobe"), []byte(probe), 0o755); err != nil {
		t.Fatal(err)
	}
	opts := Options{SessionDir: dir, Audio: externalRecording(t), Engine: EngineWhisperX, Log: io.Discard}
	if _, err := Run(opts); err != nil {
		t.Fatal(err)
	}
	if offset, err := AudioOffset(dir); err != nil || offset != 0.75 {
		t.Fatalf("expected recording offset of 0.75 s, got %g (%v)", offset, err)
	}
}

func TestComputeProbesOnlyForAutoDevice(t *testing.T) {
	for _, tc := range []struct {
		platform, pref string
		want           int
	}{
		{"darwin", "auto", 0}, {"darwin", "", 0}, {"linux", "cpu", 0}, {"linux", "cuda", 0}, {"linux", "auto", 1}, {"linux", "", 1},
	} {
		calls := 0
		probe := func() bool { calls++; return true }
		resolveCompute(tc.pref, "auto", tc.platform, probe)
		if calls != tc.want {
			t.Errorf("%s device %q: %d probes, want %d", tc.platform, tc.pref, calls, tc.want)
		}
	}
}

func whisperWords(metadata string) []byte {
	word := `{"word":"save","start":0.5` + metadata + `}`
	return []byte(`{"segments":[{"start":0,"end":2,"text":"Save","words":[` + strings.Repeat(word+",", 28) + word + `]}]}`)
}

func TestWhisperWordMetadataAllocation(t *testing.T) {
	// Only the start time is optional timing information carried forward.
	// End and confidence still have to parse, but need no separate objects.
	allocs := func(metadata string) float64 {
		raw := whisperWords(metadata)
		return testing.AllocsPerRun(10, func() {
			segs, err := parseWhisperX(raw)
			if err != nil || len(segs) != 1 || len(segs[0].words) != 29 {
				t.Fatalf("unexpected result: %v, %v", segs, err)
			}
		})
	}
	plain := allocs("")
	if extra := allocs(`,"end":0.9,"score":0.8`) - plain; extra > 2 {
		t.Fatalf("optional metadata added %.0f allocations for 29 words", extra)
	}
}

func TestAlignedWordStorage(t *testing.T) {
	segs, err := parseWhisperX(whisperWords(""))
	if err != nil {
		t.Fatal(err)
	}
	us, err := mapSegments(segs, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, words := range [][]timeline.Word{segs[0].words, us[0].Words} {
		if len(words) != 29 || cap(words) > 29 {
			t.Errorf("alignment length=%d capacity=%d; segment contains 29 words", len(words), cap(words))
		}
	}
}

func BenchmarkMapSegments(b *testing.B) {
	words := make([]timeline.Word, 29)
	for i := range words {
		words[i] = timeline.Word{W: "Save", T: float64(i)}
	}
	segs := make([]segment, 1000)
	for i := range segs {
		segs[i] = segment{start: float64(i), end: float64(i + 30), text: "Save", words: words}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := mapSegments(segs, .5); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkWhisperWordMetadata(b *testing.B) {
	raw := whisperWords(`,"end":0.9,"score":0.8`)
	for i := 0; i < b.N; i++ {
		if _, err := parseWhisperX(raw); err != nil {
			b.Fatal(err)
		}
	}
}

func TestSegmentIDsAllocateOnlyTheResult(t *testing.T) {
	segs := make([]segment, 1024)
	for i := range segs {
		segs[i].text = "Save"
	}
	allocs := testing.AllocsPerRun(3, func() {
		rows, err := mapSegments(segs, 0)
		if err != nil || len(rows) != len(segs) {
			t.Fatalf("got %d utterances, %v", len(rows), err)
		}
		if rows[0].ID != "utt-001" || rows[99].ID != "utt-100" || rows[999].ID != "utt-1000" {
			t.Fatalf("unexpected utterance IDs: %s, %s, %s", rows[0].ID, rows[99].ID, rows[999].ID)
		}
	})
	// The utterance slice and one final string per numbered utterance.
	if allocs > float64(len(segs)+2) {
		t.Errorf("mapping %d untimed segments allocated %.0f objects", len(segs), allocs)
	}
}
