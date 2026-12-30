package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/session"
)

func TestOversizedRequestPreservesDestination(t *testing.T) {
	dir, repo := mappableSession(t)
	path := filepath.Join(dir, session.FindingsFile)
	first, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// One large interaction appears in all 65 findings' evidence windows.
	var findings, refs strings.Builder
	for i := 1; i <= 65; i++ {
		findings.WriteString(strings.ReplaceAll(string(first), "F-001", fmt.Sprintf("F-%03d", i)))
		fmt.Fprintf(&refs, `{"id":"R-%03d","finding":"F-%03d","session":"s","path":"src/Save.tsx","role":"owner","status":"proposed"}`+"\n", i, i)
	}
	for name, data := range map[string]string{
		session.FindingsFile: findings.String(),
		session.RefsFile:     refs.String(),
		session.TimelineFile: `{"t":0,"src":"speech","id":"utt-001","payload":{"text":"Save","t1":1}}
{"t":1,"src":"event","id":"ev-001","payload":{"kind":"click","selector":"` + strings.Repeat("x", 1<<20) + `"}}
`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for name, args := range map[string][]string{
		"draft":  {"draft", "tests"},
		"map":    {"map", "code", "-repo", repo},
		"issues": {"map", "code", "-render"},
	} {
		t.Run(name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "request.md")
			const prior = "prior document\n"
			if err := os.WriteFile(out, []byte(prior), 0o600); err != nil {
				t.Fatal(err)
			}
			code, stdout, stderr := runStatusCommand(t, append(args, "-session", dir, "-out", out)...)
			if code != 1 || stdout != "" || !strings.Contains(stderr, "64 MiB") || !strings.Contains(strings.ToLower(stderr), "narrow") {
				t.Fatalf("expected actionable size refusal without output, got exit %d, %d stdout bytes and %.180s", code, len(stdout), stderr)
			}
			if b, err := os.ReadFile(out); err != nil || string(b) != prior {
				t.Fatalf("refused output touched the destination: %v", err)
			}
		})
	}
}

func TestOversizedPlanKeepsPriorDocument(t *testing.T) {
	dir := miniSession(t)
	// Multiple accepted drafts can cite the same imported finding.
	finding := `{"id":"F-001","t":0,"type":"` + strings.Repeat("x", 1<<20) + `"}`
	var rows strings.Builder
	for i := 1; i <= 65; i++ {
		fmt.Fprintf(&rows, `{"id":"T-%03d","finding":"F-001","session":"s","severity":2,"steps":["Save."]}`+"\n", i)
		fmt.Fprintf(&rows, `{"kind":"decision","test":"T-%03d","decision":"accepted"}`+"\n", i)
	}
	for file, data := range map[string]string{session.FindingsFile: finding, session.TestsFile: rows.String(), "plan.md": "prior plan"} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	out := filepath.Join(dir, "plan.md")
	code, stdout, stderr := runStatusCommand(t, "draft", "tests", "-render", "-session", dir, "-out", out)
	if code != 1 || stdout != "" || !strings.Contains(stderr, "64 MiB") {
		t.Fatalf("plan size refusal: exit %d, stdout %d bytes, stderr %.120s", code, len(stdout), stderr)
	}
	if b, err := os.ReadFile(out); err != nil || string(b) != "prior plan" {
		t.Errorf("size refusal changed the plan: %v", err)
	}
}
