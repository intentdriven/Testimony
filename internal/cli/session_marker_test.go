package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/session"
)

func TestExplicitSessionRejectsUnrelatedManifest(t *testing.T) {
	for _, cmd := range []string{"merge", "report"} {
		t.Run(cmd, func(t *testing.T) {
			dir := t.TempDir()
			report := filepath.Join(dir, session.ReportFile)
			if err := os.WriteFile(filepath.Join(dir, session.ManifestFile), []byte(`{"manifest_version":3,"name":"Settings"}`), 0o600); err != nil {
				t.Fatal(err)
			}
			const prior = "# Original report\n"
			if err := os.WriteFile(report, []byte(prior), 0o600); err != nil {
				t.Fatal(err)
			}
			code, out, msg := runStatusCommand(t, cmd, "-session", dir)
			if code != 2 || out != "" || !strings.Contains(msg, "-session") || !strings.Contains(msg, "manifest") {
				t.Errorf("expected invalid session, got exit %d and %s", code, msg)
			}
			if b, err := os.ReadFile(report); err != nil || string(b) != prior {
				t.Fatalf("changed unrelated report: %v", err)
			}
			if _, err := os.Stat(filepath.Join(dir, session.TimelineFile)); !os.IsNotExist(err) {
				t.Fatalf("wrote an unrelated timeline: %v", err)
			}
		})
	}
}

func TestExplicitReviewWithoutManifest(t *testing.T) {
	for _, args := range [][]string{{"review"}, {"review", "findings"}} {
		dir := t.TempDir()
		const finding = `{"id":"F-001","t":0,"type":"bug","severity":3,"mode":"A","quote":"Save","evidence":["utt-001"],"status":"unverified"}`
		if err := os.WriteFile(filepath.Join(dir, session.FindingsFile), []byte(finding+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if code, _, msg := runStatusCommand(t, append(args, "-session", dir, "-finding", "F-001", "-verdict", "confirmed")...); code != 0 {
			t.Errorf("file-only %v failed: exit %d, %s", args, code, msg)
		}
	}
}
