package webui

import (
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/intentdriven/Testimony/internal/analyze"
	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
)

func (l *library) merge(w http.ResponseWriter, r *http.Request, dir string, m session.Manifest) {
	if !session.HasFile(dir, session.TranscriptFile) && !session.HasFile(dir, session.InteractionsFile) {
		http.Error(w, "No transcript or interactions to merge.", 400)
		return
	}
	if _, _, err := timeline.MergeNew(dir); err != nil {
		if message := evidenceLimitMessage(err); message != "" {
			http.Error(w, message, http.StatusUnprocessableEntity)
			return
		}
		if errors.Is(err, timeline.ErrOutput) {
			http.Error(w, "Check that timeline.jsonl is writable in the session folder.", http.StatusUnprocessableEntity)
			return
		}
		http.Error(w, "Could not build a new timeline. Check the files and refresh when recording is finished.", 409)
		return
	}
	sendJSON(w, map[string]bool{"merged": true})
}

func (l *library) analysis(w http.ResponseWriter, r *http.Request, dir string, m session.Manifest) {
	request, err := analyze.EmitRequestContext(r.Context(), dir)
	if r.Context().Err() != nil {
		return
	}
	if errors.Is(err, session.ErrDocumentTooLarge) {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	if err != nil {
		http.Error(w, "Cannot prepare an analysis request. Check the timeline.", 422)
		return
	}
	sendDocument(w, r, "text/plain", "analysis-request.md", request)
}

func (l *library) ingest(w http.ResponseWriter, r *http.Request, dir string, m session.Manifest) {
	// Accept the answer only. No model is contacted and no claim about the
	// answer's origin is inferred from the fact that it came from a local file.
	provenance, err := analyze.NewProvenance("", "", time.Now().Format(time.DateOnly))
	if err != nil {
		http.Error(w, "Cannot prepare the analysis record.", 500)
		return
	}
	rows, err := analyze.IngestNew(dir, http.MaxBytesReader(w, r.Body, session.MaxAnswerBytes), provenance)
	if errors.Is(err, session.ErrSessionBusy) {
		http.Error(w, "The session is busy. Wait for the current command to finish, then check the timeline and try again.", http.StatusConflict)
		return
	}
	if errors.Is(err, session.ErrSourceChanged) {
		http.Error(w, "The timeline changed. Refresh the session and check the answer against the current evidence.", http.StatusConflict)
		return
	}
	if errors.Is(err, os.ErrExist) {
		http.Error(w, "This session already has findings. Refresh to review them.", 409)
		return
	}
	if err != nil {
		http.Error(w, "Cannot import these findings. Check the answer JSON, quotes and evidence IDs against the analysis request.", 422)
		return
	}
	sendJSON(w, reviewState(rows, nil))
}
