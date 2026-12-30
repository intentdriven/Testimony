package webui

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"

	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
	"github.com/intentdriven/Testimony/internal/transcribe"
)

type speechState struct {
	Ready       bool   `json:"ready"`
	EngineReady bool   `json:"engineReady"`
	ModelReady  bool   `json:"modelReady"`
	TinyReady   bool   `json:"tinyReady"`
	EnglishOnly bool   `json:"englishOnly"` // the model cannot recognize Language
	Model       string `json:"model"`
	Language    string `json:"language"`
	Reason      string `json:"reason,omitempty"`
}

// The guide installs exactly one known model. Other model paths always
// come from the operator's launch command, never from browser input.
func tinyEnglish() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	path := filepath.Join(home, "models", "ggml-tiny.en.bin")
	// A partial file should not unlock the shortcut. The setup command
	// verifies the full digest before publishing this file.
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != 77704715 {
		return ""
	}
	return path
}

func (l *library) speechState() speechState {
	state := speechState{Model: filepath.Base(l.opts.Model), Language: l.opts.Language}
	state.TinyReady = state.Language == "en" && tinyEnglish() != ""
	var err error
	state.EngineReady, state.ModelReady, err = transcribe.CheckWhisperCpp(l.opts.Model, l.opts.Language)
	if err != nil {
		state.Reason = err.Error()
		state.EnglishOnly = errors.Is(err, transcribe.ErrEnglishOnly)
	} else {
		state.Ready = true
	}
	return state
}

func (l *library) transcribe(w http.ResponseWriter, r *http.Request, dir string, m session.Manifest) {
	model := l.opts.Model
	if r.URL.RawQuery != "" {
		if r.URL.RawQuery != "model=tiny.en" || l.opts.Language != "en" {
			http.Error(w, "Choose a supported local model.", http.StatusBadRequest)
			return
		}
		model = tinyEnglish()
		if model == "" {
			http.Error(w, "Check the Tiny English download in Speech setup.", http.StatusServiceUnavailable)
			return
		}
	}
	if _, _, err := transcribe.CheckWhisperCpp(model, l.opts.Language); err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	if !l.speech.TryLock() {
		http.Error(w, "Another transcription is running. Wait for it to finish.", 409)
		return
	}
	n, err := func() (int, error) {
		defer l.speech.Unlock()
		return transcribe.NewTranscript(r.Context(), dir, model, l.opts.Language)
	}()
	if errors.Is(err, session.ErrSessionBusy) {
		http.Error(w, "The session is busy. Wait for the current command to finish and try again.", http.StatusConflict)
		return
	}
	if errors.Is(err, transcribe.ErrExistingEvidence) {
		http.Error(w, err.Error(), 409)
		return
	}
	if errors.Is(err, transcribe.ErrTranscriptOutput) || errors.Is(err, timeline.ErrOutput) {
		name := session.TranscriptFile
		if errors.Is(err, timeline.ErrOutput) {
			name = session.TimelineFile
		}
		http.Error(w, "Check that "+name+" is writable in the session folder. Your audio is still saved.", http.StatusUnprocessableEntity)
		return
	}
	if err != nil {
		message := evidenceLimitMessage(err)
		if message == "" {
			message = "Could not transcribe. Check the recording, language and local model."
		}
		http.Error(w, message+" Your audio is still saved.", http.StatusUnprocessableEntity)
		return
	}
	sendJSON(w, map[string]int{"utterances": n})
}
