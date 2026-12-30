package sample

import (
	"bytes"
	"embed"
	"encoding/binary"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/examples"
	"github.com/intentdriven/Testimony/internal/session"
)

// Refresh the library after the embedded manifest has been read, before
// the transcript is available. No reader should see an unfinished sample.
type observedInputs struct {
	embed.FS
	onTranscript func() error
}

func (inputs observedInputs) ReadFile(name string) ([]byte, error) {
	if name == "sample-session/"+session.TranscriptFile {
		if err := inputs.onTranscript(); err != nil {
			return nil, err
		}
	}
	return inputs.FS.ReadFile(name)
}

func TestSampleIncludesNarrationAndReplay(t *testing.T) {
	r, err := Create(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{session.AudioFile, session.ScreenWebMFile} {
		b, err := os.ReadFile(filepath.Join(r.Dir, name))
		if err != nil {
			t.Error(err)
			continue
		}
		in, err := examples.Sample.ReadFile("sample-media/" + name)
		if err != nil || !bytes.Equal(in, b) {
			t.Errorf("%s differs from the embedded recording", name)
		}
		if name == session.AudioFile {
			if len(b) != 44+82*16000*2 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WAVE" ||
				binary.LittleEndian.Uint32(b[24:28]) != 16000 || binary.LittleEndian.Uint16(b[22:24]) != 1 {
				t.Fatalf("expected 82 seconds of mono 16 kHz speech, %d bytes", len(b))
			}
			for _, sec := range []int{2, 8, 16, 22, 31, 38, 48, 57, 66, 78} {
				n := 44 + sec*32000
				peak := 0
				for i := n; i < n+32000; i += 2 {
					peak = max(peak, int(int16(binary.LittleEndian.Uint16(b[i:]))))
				}
				if peak < 250 {
					t.Errorf("missing speech at %d seconds", sec)
				}
			}
		} else if len(b) < 1000 || string(b[:4]) != "\x1a\x45\xdf\xa3" {
			t.Errorf("invalid example video, %d bytes", len(b))
		}
	}
}

func TestSamplePublication(t *testing.T) {
	for _, fail := range []bool{false, true} {
		name := "success"
		if fail {
			name = "interrupted"
		}
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			checked := false
			result, err := create(root, observedInputs{examples.Sample, func() error {
				checked = true
				entries, err := os.ReadDir(root)
				if err != nil {
					t.Fatal(err)
				}
				for _, d := range entries {
					if !d.IsDir() || strings.HasPrefix(d.Name(), ".") {
						continue
					}
					if m, err := session.LoadManifest(filepath.Join(root, d.Name())); err == nil && m.Session != "" {
						t.Error("the library lists a sample before its transcript is available")
					}
				}
				if fail {
					return fs.ErrInvalid
				}
				return nil
			}})
			if !checked {
				t.Fatal("transcript was never read")
			}
			files, listErr := os.ReadDir(root)
			if listErr != nil {
				t.Fatal(listErr)
			}
			if fail {
				if !errors.Is(err, fs.ErrInvalid) || len(files) != 0 {
					t.Fatalf("interrupted sample left %d items, error %v", len(files), err)
				}
				return
			}
			if err != nil || len(files) != 1 || files[0].Name() != filepath.Base(result.Dir) {
				t.Fatalf("sample publication left %d items, error %v", len(files), err)
			}
			for _, name := range []string{session.ManifestFile, session.TimelineFile, session.ReportFile} {
				if data, err := os.ReadFile(filepath.Join(result.Dir, name)); err != nil || len(data) == 0 {
					t.Errorf("missing sample output %s, error %v", name, err)
				}
			}
		})
	}
}
