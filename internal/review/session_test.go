package review

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/coderefs"
	"github.com/intentdriven/Testimony/internal/drafttests"
	"github.com/intentdriven/Testimony/internal/session"
)

// IDs restart in every session. A copied record can match a genuine finding
// by ID and still attribute the wrong participant's judgment to this study.
func TestForeignSessionProposals(t *testing.T) {
	for _, tc := range []struct {
		file, seed, id string
		render         func(string) (string, error)
		single         Options
	}{
		{session.TestsFile, draftFixture, "T-001", drafttests.Render, Options{Kind: KindTests, Test: "T-001", Decision: "accepted"}},
		{session.RefsFile, refFixture, "R-001", coderefs.Render, Options{Kind: KindRefs, Ref: "R-001", Decision: "accepted"}},
	} {
		t.Run(tc.single.Kind, func(t *testing.T) {
			dir := writeSession(t)
			if err := session.SaveManifest(dir, session.Manifest{Session: "current"}); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, session.TimelineFile), []byte(`{"id":"utt-004","t":22,"src":"speech"}`), 0600); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, tc.file)
			if err := os.WriteFile(path, []byte(tc.seed), 0600); err != nil {
				t.Fatal(err)
			}
			check := func(action string, err error) {
				t.Helper()
				if err == nil || !strings.Contains(err.Error(), tc.file) || !strings.Contains(err.Error(), tc.id) || !strings.Contains(err.Error(), "current") {
					t.Errorf("%s: missing session mismatch for %s in %s: %v", action, tc.id, tc.file, err)
				}
			}
			var out bytes.Buffer
			walk := Options{Dir: dir, Kind: tc.single.Kind, IsTTY: true, Guided: true, In: strings.NewReader("a\ny\n"), Out: &out}
			check("guided", Run(walk))
			if out.Len() != 0 {
				t.Error("guided review displayed a proposal from another session")
			}
			single := tc.single
			single.Dir, single.Out = dir, io.Discard
			check("direct", Run(single))
			if got, err := os.ReadFile(path); err != nil || string(got) != tc.seed {
				t.Errorf("review changed %s: %v", tc.file, err)
			}
			if document, err := tc.render(dir); document != "" {
				t.Error("render attributed another session's records to this session")
			} else {
				check("render", err)
			}

			// Standalone review tolerates a missing manifest. Even when
			// the proposal omits its session, a broken manifest is an error.
			if err := os.WriteFile(filepath.Join(dir, session.ManifestFile), []byte("{"), 0600); err != nil {
				t.Fatal(err)
			}
			legacy := strings.Replace(tc.seed, `"session":"s",`, "", 1)
			if err := os.WriteFile(path, []byte(legacy), 0600); err != nil {
				t.Fatal(err)
			}
			if err := Run(single); err == nil || !strings.Contains(err.Error(), "parse manifest") {
				t.Errorf("expected malformed manifest error, got %v", err)
			}
			if got, err := os.ReadFile(path); err != nil || string(got) != legacy {
				t.Errorf("malformed manifest review changed %s: %v", tc.file, err)
			}
		})
	}
}

// Run a second reviewer exactly when the first is prompted, without making
// the result depend on a goroutine, a timer or which process runs first.
type answerAfter func() string

func (answer answerAfter) Read(b []byte) (int, error) {
	return copy(b, answer()), io.EOF
}

func TestInteractiveReviewProtectsNewDecisions(t *testing.T) {
	for _, tc := range []struct {
		file, seed, id, choice string
		reject                 Options
	}{
		{session.FindingsFile, findingsFixture, "F-001", "c", Options{Kind: KindFindings, Finding: "F-001", Verdict: "rejected"}},
		{session.TestsFile, draftFixture, "T-001", "a", Options{Kind: KindTests, Test: "T-001", Decision: "rejected"}},
		{session.RefsFile, refFixture, "R-001", "a", Options{Kind: KindRefs, Ref: "R-001", Decision: "rejected"}},
	} {
		for _, mode := range []string{"ordinary", "guided", "unrelated"} {
			t.Run(tc.reject.Kind+"/"+mode, func(t *testing.T) {
				dir := t.TempDir()
				seed := tc.seed
				if tc.reject.Kind != KindFindings {
					seed += strings.Replace(tc.seed, tc.id, tc.id[:4]+"2", 1)
				}
				path := filepath.Join(dir, tc.file)
				if err := os.WriteFile(path, []byte(seed), 0600); err != nil {
					t.Fatal(err)
				}
				var out bytes.Buffer
				var afterOther []byte
				other := tc.reject
				other.Dir, other.Out = dir, io.Discard
				if mode == "unrelated" {
					other.Finding = strings.Replace(other.Finding, "001", "002", 1)
					other.Test = strings.Replace(other.Test, "001", "002", 1)
					other.Ref = strings.Replace(other.Ref, "001", "002", 1)
				}
				input := answerAfter(func() string {
					if !strings.Contains(out.String(), tc.id) {
						t.Fatal("review was not prompted before the other decision")
					}
					if err := Run(other); err != nil {
						t.Fatal(err)
					}
					var err error
					afterOther, err = os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					if mode == "ordinary" {
						return tc.choice + "\nq\n"
					}
					return "y\nq\n"
				})
				walk := Options{Dir: dir, Kind: tc.reject.Kind, IsTTY: true, Guided: mode != "ordinary", In: input, Out: &out}
				if walk.Guided {
					walk.In = io.MultiReader(strings.NewReader(tc.choice+"\n"), input)
				}
				err := Run(walk)
				data, readErr := os.ReadFile(path)
				if readErr != nil || len(afterOther) <= len(seed) || !bytes.HasPrefix(data, afterOther) {
					t.Fatalf("other decision missing: %v", readErr)
				}
				if mode == "unrelated" {
					if err != nil || !strings.Contains(out.String(), "recorded: "+tc.id) {
						t.Fatalf("unrelated verdict blocked review: %v\n%s", err, &out)
					}
				} else if err == nil || !strings.Contains(err.Error(), tc.id) || !bytes.Equal(data, afterOther) || strings.Contains(out.String(), "recorded:") {
					t.Fatalf("stale choice should not save: %v\n%s", err, &out)
				}
			})
		}
	}
}
