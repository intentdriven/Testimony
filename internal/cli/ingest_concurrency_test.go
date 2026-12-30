package cli

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/analyze"
	"github.com/intentdriven/Testimony/internal/coderefs"
	"github.com/intentdriven/Testimony/internal/drafttests"
	"github.com/intentdriven/Testimony/internal/review"
	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
)

// Run a second command exactly when ingest starts waiting for the answer.
type beforeAnswer func()

func (f beforeAnswer) Read([]byte) (int, error) {
	f()
	return 0, io.EOF
}

func TestIngestRechecksEvidenceAfterWaitingForInput(t *testing.T) {
	const finding = `{"id":"F-001","t":0,"type":"bug","severity":3,"quote":"hi","evidence":["utt-001"]}`
	const confirmed = `{"id":"F-001","t":0,"type":"bug","severity":3,"mode":"A","quote":"hi","ui":{"selector":"#save"},"status":"unverified"}
{"kind":"verdict","finding":"F-001","verdict":"confirmed","at":"2026-12-29"}`
	const draft = `{"id":"T-001","finding":"F-001","session":"s","title":"Save","steps":["Click Save."],"expected":"Confirmed.","observed":"Nothing.","rationale_quote":"hi","severity":3}`
	const ref = `{"id":"R-001","finding":"F-001","session":"s","path":"src/settings/ProfileForm.tsx","line":46,"role":"owner"}`
	for _, tc := range []struct{ file, answer string }{
		{session.FindingsFile, finding}, {session.TestsFile, draft}, {session.RefsFile, ref},
	} {
		t.Run(tc.file, func(t *testing.T) {
			dir := miniSession(t)
			dst := filepath.Join(dir, tc.file)
			original := tc.answer + "\n"
			if err := os.WriteFile(dst, []byte(original), 0600); err != nil {
				t.Fatal(err)
			}
			if tc.file != session.FindingsFile {
				if err := os.WriteFile(filepath.Join(dir, session.FindingsFile), []byte(confirmed+"\n"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			change := beforeAnswer(func() {
				if tc.file == session.FindingsFile {
					newSpeech := `{"id":"utt-001","t0":0,"t1":1,"text":"no"}`
					if err := os.WriteFile(filepath.Join(dir, session.TranscriptFile), []byte(newSpeech), 0600); err != nil {
						t.Fatal(err)
					}
					if _, _, err := timeline.Merge(dir); err != nil {
						t.Fatal(err)
					}
					return
				}
				err := review.Run(review.Options{Kind: "findings", Dir: dir, Finding: "F-001", Verdict: "rejected", Today: "2026-12-30", Out: io.Discard})
				if err != nil {
					t.Fatal(err)
				}
			})
			r := io.MultiReader(change, strings.NewReader("["+tc.answer+"]"))
			var err error
			switch tc.file {
			case session.FindingsFile:
				prov, provErr := analyze.NewProvenance("", "", "2026-12-30")
				if provErr != nil {
					t.Fatal(provErr)
				}
				_, err = analyze.Ingest(dir, r, prov)
			case session.TestsFile:
				_, err = drafttests.Ingest(dir, r)
			case session.RefsFile:
				_, err = coderefs.Ingest(dir, "../coderefs/testdata/repo", r)
			}
			if err == nil || !strings.Contains(err.Error(), "changed") {
				t.Errorf("expected changed evidence refusal, got %v", err)
			}
			if b, err := os.ReadFile(dst); err != nil || string(b) != original {
				t.Errorf("prior output changed after concurrent edit: %v", err)
			}
		})
	}
}
