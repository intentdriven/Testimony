package webui

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
	"github.com/intentdriven/Testimony/internal/transcribe"
)

// The browser decodes the selected file or microphone into signed, little-endian
// mono PCM. Stream it to disk so a long recording never needs a second copy in Go.
const (
	rate          = 16000
	maxAudioBytes = 2 * 60 * 60 * rate * 2
	maxVideoBytes = 512 << 20
	maxMetaBytes  = 16 << 10
)

type metadata struct {
	Offset      *float64 `json:"offset_seconds"`
	App         string   `json:"app"`
	Participant string   `json:"participant"`
	Tasks       []string `json:"tasks"`
	Start       int64    `json:"t0_epoch_ms"`
}

// A valid input can grow when the timeline adds IDs and source fields.
// Report the relevant limit without exposing the server's working path.
func evidenceLimitMessage(err error) string {
	switch {
	case errors.Is(err, bufio.ErrTooLong), errors.Is(err, session.ErrJSONLLineLimit):
		return "A JSONL record exceeds 4 MiB in the input or merged timeline. Shorten the largest record."
	case errors.Is(err, session.ErrJSONLFileLimit):
		return "Each JSONL file, including the merged timeline, must fit within 16 MiB. Use a shorter session."
	}
	return ""
}

func (l *library) create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxAudioBytes+maxVideoBytes+2*session.MaxJSONLBytes+(1<<20))
	stage, err := os.MkdirTemp(l.opts.Root, ".import-")
	if err != nil {
		http.Error(w, "Cannot create a session. Check the library permissions.", 500)
		return
	}
	defer os.RemoveAll(stage)

	m, files, err := readUpload(r, stage)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	dir, err := os.MkdirTemp(l.opts.Root, "session-")
	if err != nil {
		http.Error(w, "Cannot create a session. Check available disk space.", 500)
		return
	}
	// Until the manifest is published, the new folder is invisible to readers.
	published := false
	defer func() {
		if !published {
			os.Remove(dir) // remove only an empty directory on failure
		}
	}()
	m.Session = filepath.Base(dir)
	if err := session.SaveManifest(stage, m); err != nil {
		http.Error(w, "Cannot save session details.", 500)
		return
	}
	if slices.Contains(files, session.TranscriptFile) || slices.Contains(files, session.InteractionsFile) {
		speech, events, err := timeline.Merge(stage)
		if err != nil || speech+events == 0 {
			message := evidenceLimitMessage(err)
			if message == "" {
				message = "Cannot merge these files. Check that the transcript and interactions use Testimony JSONL with valid times."
			}
			http.Error(w, message, http.StatusBadRequest)
			return
		}
		files = append(files, session.TimelineFile)
	}
	lock, err := session.LockPipeline(dir)
	if err != nil {
		http.Error(w, "Cannot open the new session for writing.", 500)
		return
	}
	// Other tabs can use the session as soon as its manifest is visible.
	// A slow HTTP response must not keep its pipeline lock.
	err = session.Publish(dir, stage, append(files, session.ManifestFile)...)
	lock.Close()
	if err != nil {
		http.Error(w, "Cannot save this session. Check the available disk space and try again.", 500)
		return
	}
	published = true
	sendJSON(w, map[string]string{"id": m.Session})
}

func readUpload(r *http.Request, stage string) (session.Manifest, []string, error) {
	var m session.Manifest
	reader, err := r.MultipartReader()
	if err != nil {
		return m, nil, errors.New("Choose a recording or a Testimony evidence file.")
	}
	var meta metadata
	seen := make(map[string]bool)
	var files []string
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return m, nil, errors.New("The upload is incomplete or too large.")
		}
		name := part.FormName()
		if seen[name] {
			return m, nil, errors.New("Choose only one file of each type.")
		}
		seen[name] = true
		if name == "meta" {
			if !readFormObject(part, maxMetaBytes, &meta) || meta.Start < 0 || meta.Start > 253402300799999 {
				return m, nil, errors.New("Check the session details and the start time.")
			}
			continue
		}
		file := map[string]string{"audio": session.AudioFile, "transcript": session.TranscriptFile, "interactions": session.InteractionsFile}[name]
		var src io.Reader = part
		if name == "video" {
			video := bufio.NewReader(part)
			header, err := video.Peek(videoHeaderBytes)
			file, _ = videoFormat(header)
			if file == "" || (err != nil && err != io.EOF) {
				return m, nil, errors.New("Use a WebM or MP4 screen recording.")
			}
			src = video
		}
		if file == "" {
			return m, nil, errors.New("Unknown evidence file.")
		}
		if err := savePart(stage, file, src); err != nil {
			return m, nil, fmt.Errorf("%s: %w", file, err)
		}
		files = append(files, file)
	}
	if len(files) == 0 || !seen["meta"] {
		return m, nil, errors.New("Choose a recording or a Testimony evidence file.")
	}
	if seen["video"] && !seen["audio"] {
		return m, nil, errors.New("Include the microphone audio with the screen recording.")
	}
	if meta.Offset != nil {
		if !seen["audio"] || transcribe.SaveAudioOffset(stage, *meta.Offset) != nil {
			return m, nil, errors.New("Check the recording and its offset in seconds.")
		}
		files = append(files, session.AudioOffsetFile)
	}
	if meta.Start == 0 {
		if seen["interactions"] {
			return m, nil, errors.New("Enter the original session start time to align the interactions.")
		}
		meta.Start = time.Now().UnixMilli()
	}
	m = session.Manifest{App: strings.TrimSpace(meta.App), Participant: strings.TrimSpace(meta.Participant), Tasks: meta.Tasks, T0EpochMS: meta.Start}
	if m.Participant == "" {
		m.Participant = "P1"
	}
	return m, files, nil
}

func savePart(stage, file string, src io.Reader) (err error) {
	f, err := session.OpenFileNoFollow(filepath.Join(stage, file), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return errors.New("could not create the file")
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil && err == nil {
			err = errors.New("could not finish saving")
		}
	}()
	limit := int64(session.MaxJSONLBytes)
	switch file {
	case session.ScreenFile, session.ScreenWebMFile:
		limit = maxVideoBytes
	case session.AudioFile:
		limit = maxAudioBytes
		if _, err = f.Seek(44, io.SeekStart); err != nil {
			return errors.New("cannot reserve the WAV header")
		}
	}
	n, err := io.Copy(f, io.LimitReader(src, limit+1))
	if err != nil || n == 0 {
		return errors.New("empty or incomplete data, check the file and available space")
	}
	if n > limit {
		return errors.New("file exceeds the import limit")
	}
	if file == session.AudioFile {
		if n%2 != 0 {
			return errors.New("incomplete audio sample")
		}
		if _, err = f.WriteAt(wavHeader(uint32(n)), 0); err != nil {
			return errors.New("could not finalize the recording")
		}
	}
	return nil
}

func wavHeader(size uint32) []byte {
	// PCM WAVEFORMAT, one 16-bit channel, two bytes per sample.
	buf := []byte("RIFF")
	buf = binary.LittleEndian.AppendUint32(buf, 36+size)
	buf = append(buf, "WAVEfmt "...)
	for _, v := range []uint32{16, 1 | (1 << 16), rate, rate * 2, 2 | (16 << 16)} {
		buf = binary.LittleEndian.AppendUint32(buf, v)
	}
	buf = append(buf, "data"...)
	return binary.LittleEndian.AppendUint32(buf, size)
}
