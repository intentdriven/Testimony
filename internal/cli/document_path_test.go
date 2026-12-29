package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/session"
)

// Don't use filepath.Join on the suffix. The filesystem traverses the
// linked directory before its parent, which a lexical clean would erase.
func linkedParent(t *testing.T, dir string) string {
	t.Helper()
	child := filepath.Join(dir, "child")
	if err := os.Mkdir(child, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "workspace")
	if err := os.Symlink(child, link); err != nil {
		t.Fatal(err)
	}
	return link + "/.."
}

func TestDocumentOutputUsesPhysicalParent(t *testing.T) {
	dir, repo := mappableSession(t)
	parent := linkedParent(t, dir)
	for _, tc := range []struct {
		args []string
		name string
	}{
		{[]string{"analyze"}, session.ManifestFile},
		{[]string{"draft", "tests"}, session.FindingsFile},
		{[]string{"map", "code", "-repo", repo}, "request.md"},
	} {
		path := filepath.Join(dir, tc.name)
		before, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		code, _, msg := runStatusCommand(t, append(tc.args, "-session", dir, "-out", parent+"/"+tc.name)...)
		if code != 2 || !strings.Contains(msg, "-out") {
			t.Errorf("%s: expected usage error, got exit %d", tc.name, code)
		}
		if after, e := os.ReadFile(path); string(after) != string(before) || os.IsNotExist(e) != os.IsNotExist(err) {
			t.Fatalf("unexpected write to %s", tc.name)
		}
	}
	out := t.TempDir()
	alias := linkedParent(t, out)
	code, _, msg := runStatusCommand(t, "map", "code", "-repo", repo, "-session", dir, "-out", alias+"/request.md")
	if code != 0 {
		t.Fatalf("outside output rejected: %s", msg)
	}
	if data, err := os.ReadFile(filepath.Join(out, "request.md")); err != nil || len(data) == 0 {
		t.Fatalf("outside output missing: %v", err)
	}
}

func TestMapReadsPhysicalRepository(t *testing.T) {
	dir, repo := mappableSession(t)
	alias := linkedParent(t, repo)
	actual, err := filepath.EvalSymlinks(repo)
	if err != nil {
		t.Fatal(err)
	}
	code, doc, msg := runStatusCommand(t, "map", "code", "-repo", alias, "-session", dir)
	if code != 0 || !strings.Contains(doc, actual) {
		t.Errorf("mapping named the wrong repository: exit %d, %s", code, msg)
	}
	answer := filepath.Join(t.TempDir(), "answer.json")
	if err := os.WriteFile(answer, []byte(goodMapAnswer), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, msg = runStatusCommand(t, "map", "code", "-repo", alias, "-session", dir, "-ingest", answer)
	if code != 0 {
		t.Errorf("unreadable physical source: exit %d, %s", code, msg)
	}
}
