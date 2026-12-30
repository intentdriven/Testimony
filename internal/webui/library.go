package webui

import (
	"cmp"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/intentdriven/Testimony/internal/analyze"
	"github.com/intentdriven/Testimony/internal/report"
	"github.com/intentdriven/Testimony/internal/review"
	"github.com/intentdriven/Testimony/internal/sample"
	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
	"github.com/intentdriven/Testimony/internal/transcribe"
)

type summary struct {
	ID          string `json:"id"`
	App         string `json:"app"`
	Participant string `json:"participant"`
	Start       int64  `json:"t0_epoch_ms"`
}

func (l *library) list(w http.ResponseWriter, r *http.Request) {
	if r.Context().Err() != nil {
		return
	}
	items, skipped, err := l.summaries(r.Context())
	if err != nil {
		if r.Context().Err() == nil {
			http.Error(w, "Cannot read the session library. Check the directory permissions.", 500)
		}
		return
	}
	sendJSON(w, map[string]any{"sessions": items, "unreadable": skipped, "speech": l.speechState()})
}

func (l *library) summaries(ctx context.Context) ([]summary, int, error) {
	dir, err := os.OpenFile(l.opts.Root, os.O_RDONLY|syscall.O_DIRECTORY, 0)
	if err != nil {
		return nil, 0, err
	}
	defer dir.Close()
	// Keep only session summaries. The library can also contain unrelated
	// files, and navigation can cancel a scan before the directory ends.
	items := make([]summary, 0)
	skipped := 0
	for {
		if err := ctx.Err(); err != nil {
			return nil, 0, err
		}
		entries, err := dir.ReadDir(128)
		if err != nil && err != io.EOF {
			return nil, 0, err
		}
		for _, d := range entries {
			if !d.IsDir() || !visibleID(d.Name()) {
				continue
			}
			if err := ctx.Err(); err != nil {
				return nil, 0, err
			}
			m, err := session.LoadManifest(filepath.Join(l.opts.Root, d.Name()))
			if err != nil {
				if !errors.Is(err, os.ErrNotExist) {
					skipped++
				}
				continue
			}
			if m.Session != "" {
				items = append(items, summary{d.Name(), m.App, m.Participant, m.T0EpochMS})
			}
		}
		if err == io.EOF {
			break
		}
	}
	slices.SortFunc(items, func(a, b summary) int {
		if a.Start == b.Start {
			return strings.Compare(a.ID, b.ID)
		}
		return cmp.Compare(b.Start, a.Start)
	})
	return items, skipped, nil
}

func (l *library) sample(w http.ResponseWriter, r *http.Request) {
	result, err := sample.Create(l.opts.Root)
	if err != nil {
		http.Error(w, "Could not create a sample. Check available space and directory permissions.", 500)
		return
	}
	sendJSON(w, map[string]string{"id": filepath.Base(result.Dir)})
}

// Only direct child directories are sessions. Never use the manifest's
// self-reported name as a path.
func visibleID(id string) bool {
	return id != "" && !strings.HasPrefix(id, ".") && !strings.ContainsAny(id, "/\\\x00") && utf8.ValidString(id)
}

type sessionHandler func(http.ResponseWriter, *http.Request, string, session.Manifest)

func (l *library) withSession(next sessionHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if (r.Method == http.MethodGet || r.Method == http.MethodHead) && r.Context().Err() != nil {
			return
		}
		id := r.PathValue("id")
		if !visibleID(id) {
			http.NotFound(w, r)
			return
		}
		dir := filepath.Join(l.opts.Root, id)
		info, err := os.Lstat(dir)
		if err != nil || !info.IsDir() {
			http.NotFound(w, r)
			return
		}
		m, err := session.LoadManifest(dir)
		if err != nil || m.Session == "" {
			http.Error(w, "Cannot open this session. Check its manifest.", 404)
			return
		}
		next(w, r, dir, m)
	}
}

type finding struct {
	analyze.Finding
	Of string `json:"of,omitempty"`
	At string `json:"at,omitempty"`
}

type detail struct {
	findingState
	Links         map[string]string `json:"links"`
	Transcript    bool              `json:"transcript"`
	Interactions  bool              `json:"interactions"`
	Audio         bool              `json:"audio"`
	Video         bool              `json:"video"`
	CanTranscribe bool              `json:"canTranscribe"`
	Offset        float64           `json:"offset"`
	AudioError    string            `json:"audioError,omitempty"`
	ID            string            `json:"id"`
	Manifest      session.Manifest  `json:"manifest"`
	Merged        bool              `json:"merged"`
	Timeline      []timeline.Entry  `json:"timeline"`
}

type findingState struct {
	Findings []finding `json:"findings"`
	Revision string    `json:"revision"`
}

// Leave word timings and custom metadata in the saved evidence. A window
// always comes from the server's time bounds, never the supplied payload.
func playerFields(src string, payload map[string]any) map[string]any {
	if payload == nil {
		return map[string]any{}
	}
	for key, value := range payload {
		switch value.(type) {
		case string:
			if key == "text" || (src == "speech" && key == "speaker") ||
				(src == "event" && (key == "kind" || key == "route" || key == "selector" || key == "value")) {
				continue
			}
		case float64:
			if src == "speech" && key == "t1" {
				continue
			}
		}
		delete(payload, key)
	}
	return payload
}

func (l *library) detail(w http.ResponseWriter, r *http.Request, dir string, m session.Manifest) {
	if r.Context().Err() != nil {
		return
	}
	data := detail{ID: filepath.Base(dir), Manifest: m, Timeline: []timeline.Entry{}}
	if video, _ := openVideo(dir); video != nil {
		data.Video = true
		video.Close()
	}
	if info, err := os.Lstat(filepath.Join(dir, session.AudioFile)); err == nil && info.Mode().IsRegular() && info.Size() > 0 {
		if offset, err := transcribe.AudioOffset(dir); err == nil {
			data.Audio = true
			data.Offset = offset
		} else {
			data.AudioError = "Check audio.offset.json before playing the recording."
		}
	}
	data.Transcript = session.HasFile(dir, session.TranscriptFile)
	data.Interactions = session.HasFile(dir, session.InteractionsFile)
	hasSpeech := false
	entries, err := analyze.LoadTimelineContext(r.Context(), dir, playerFields)
	if r.Context().Err() != nil {
		return
	}
	if err == nil {
		data.Merged = true
		for i := range entries {
			if r.Context().Err() != nil {
				return
			}
			// Match the visible IDs and speech used to validate quotes.
			e := &entries[i]
			e.ID = session.SafeText(e.ID)
			if e.Src == "speech" {
				// Use the exact inclusive report bounds without duplicating
				// event payloads for every overlapping utterance.
				lo, hi := timeline.WindowBounds(e.T, timeline.SpeechEnd(*e), report.DefaultWindow)
				e.Payload["window"] = [2]float64{lo, hi}
				hasSpeech = true
				if text, ok := e.Payload["text"].(string); ok {
					if visible := session.SafeText(text); visible != text {
						e.Payload["text"] = visible
					}
				}
			} else {
				if data.Video {
					lo, hi := timeline.WindowBounds(e.T, e.T, report.DefaultWindow)
					e.Payload["window"] = [2]float64{lo, hi}
				}
				if e.Payload["kind"] == timeline.TerminalOutputKind {
					// Retain terminal line boundaries while removing control
					// characters that could reorder or obscure visible text.
					if _, ok := e.Payload["text"].(string); ok {
						e.Payload["text"] = session.SafeTextLines(e.DisplayText())
					}
				}
			}
		}
		if entries != nil {
			data.Timeline = entries
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		http.Error(w, "Cannot read timeline.jsonl. Check the file before merging again.", 422)
		return
	}
	if r.Context().Err() != nil {
		return
	}
	_, fs, vs, err := analyze.LoadContext(r.Context(), dir)
	if r.Context().Err() != nil {
		return
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		http.Error(w, "Cannot read findings.jsonl. Check the file before reviewing.", 422)
		return
	}
	// A CLI merge may produce an empty timeline before any transcript
	// exists. NewTranscript checks the exact inputs again under lock.
	data.CanTranscribe = data.Audio && !data.Transcript && !hasSpeech &&
		(len(data.Timeline) == 0 || data.Interactions) && errors.Is(err, os.ErrNotExist)
	data.findingState = reviewStateContext(r.Context(), fs, vs)
	if r.Context().Err() != nil {
		return
	}
	choice := "recording=1"
	if data.Merged {
		choice = "timeline=1"
	}
	data.Links = map[string]string{
		"report":   l.access.download(data.ID, "report", choice),
		"analysis": l.access.download(data.ID, "analysis", ""),
	}
	if data.Audio {
		data.Links["audio"] = l.access.download(data.ID, "audio", "")
	}
	if data.Video {
		data.Links["video"] = l.access.download(data.ID, "video", "")
	}
	if r.Context().Err() == nil {
		sendJSON(w, data)
	}
}

func reviewState(fs []analyze.Finding, vs []analyze.Verdict) findingState {
	return reviewStateContext(context.Background(), fs, vs)
}

func reviewStateContext(ctx context.Context, fs []analyze.Finding, vs []analyze.Verdict) findingState {
	rev := review.Revision(fs, vs)
	if ctx.Err() != nil {
		return findingState{}
	}
	data := findingState{Findings: make([]finding, 0, len(fs)), Revision: rev}
	statuses := analyze.EffectiveStatus(fs, vs)
	for _, f := range fs {
		if ctx.Err() != nil {
			return findingState{}
		}
		status := statuses[f.ID]
		f.Status = status.Value
		// Project only the displayed values. The revision represents the
		// original records. Match verdicts by the stored ID before using
		// the same visible IDs that the CLI accepts for confirmation.
		f.ID = session.SafeText(f.ID)
		f.Quote = session.SafeText(f.Quote)
		f.Evidence = slices.Clone(f.Evidence)
		for i, id := range f.Evidence {
			f.Evidence[i] = session.SafeText(id)
		}
		data.Findings = append(data.Findings, finding{f, session.SafeText(status.Of), status.At})
	}
	return data
}

func (l *library) export(w http.ResponseWriter, r *http.Request, dir string, m session.Manifest) {
	choice := r.URL.RawQuery
	if choice != "" && choice != "recording=1" && choice != "timeline=1" {
		http.Error(w, "Invalid report choice.", http.StatusBadRequest)
		return
	}
	release, err := report.LockInputs(dir)
	if err != nil {
		exportError(w, http.StatusConflict)
		return
	}
	md, recordingOnly, err := report.RenderExport(r.Context(), dir)
	release()
	if r.Context().Err() != nil {
		return
	}
	if err != nil {
		http.Error(w, "Cannot render the report. Check the session timeline and findings.", 422)
		return
	}
	// Match the document we rendered to the choice in the open dialog.
	// The timeline might appear or disappear while the operator decides.
	if choice == "recording=1" && !recordingOnly || choice == "timeline=1" && recordingOnly {
		exportError(w, http.StatusConflict)
		return
	}
	sendDocument(w, r, "text/markdown", exportBase(dir, m)+"-report.md", md)
}

type reviewDecision struct{ Revision, Finding, Verdict string }

func (l *library) review(w http.ResponseWriter, r *http.Request, dir string, m session.Manifest) {
	var decision reviewDecision
	if !readFormObject(r.Body, 4096, &decision) || decision.Revision == "" || !analyze.IsFindingID(decision.Finding) {
		http.Error(w, "Choose a finding and a verdict.", 400)
		return
	}
	state, status, message := saveReview(dir, decision)
	if status != http.StatusOK {
		http.Error(w, message, status)
		return
	}
	sendJSON(w, state)
}

// The append lock belongs to the session's findings file. A slow decision
// in one study must not hold up reviews of unrelated sessions.
func saveReview(dir string, decision reviewDecision) (findingState, int, string) {
	fs, vs, err := analyze.LoadFindings(dir)
	const stale = "The findings changed. Refresh the session and check the evidence again."
	if err != nil || decision.Revision != review.Revision(fs, vs) {
		return findingState{}, http.StatusConflict, stale
	}
	rec, err := review.RecordAtRevision(review.Options{
		Dir: dir, Finding: decision.Finding, Verdict: decision.Verdict,
		Today: time.Now().Format(time.DateOnly),
	}, fs, decision.Revision)
	if errors.Is(err, review.ErrStaleReview) {
		return findingState{}, http.StatusConflict, stale
	}
	if err != nil {
		return findingState{}, http.StatusBadRequest, "Could not save this verdict. Check the finding, duplicate target and write permissions."
	}
	return reviewState(fs, append(vs, rec)), http.StatusOK, ""
}

func (l *library) audio(w http.ResponseWriter, r *http.Request, dir string, m session.Manifest) {
	f, err := session.OpenFileNoFollowRead(filepath.Join(dir, session.AudioFile))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "audio/wav")
	http.ServeContent(w, r, session.AudioFile, time.Time{}, f)
}
