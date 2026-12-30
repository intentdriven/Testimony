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

func TestMapOutputChecksDirectoryIdentity(t *testing.T) {
	for _, names := range [][2]string{{"Session", "Session"}, {"Study", "study"}, {"Café", "Cafe\u0301"}, {"Test", "Test backup"}} {
		t.Run(names[0], func(t *testing.T) {
			original, repo := mappableSession(t)
			root := t.TempDir()
			dir, alternate := filepath.Join(root, names[0]), filepath.Join(root, names[1])
			if err := os.Rename(original, dir); err != nil {
				t.Fatal(err)
			}
			// An alternate spelling can name the same directory or a separate
			// sibling. Ask the filesystem so both cases have a real assertion.
			if err := os.MkdirAll(alternate, 0700); err != nil {
				t.Fatal(err)
			}
			study, err := os.Stat(dir)
			if err != nil {
				t.Fatal(err)
			}
			other, err := os.Stat(alternate)
			if err != nil {
				t.Fatal(err)
			}
			same := os.SameFile(study, other)
			inner, link := filepath.Join(alternate, "notes"), filepath.Join(root, "linked")
			if err := os.Mkdir(inner, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(inner, link); err != nil {
				t.Fatal(err)
			}
			for _, dest := range []string{alternate, inner, link} {
				path := filepath.Join(dest, "request.md")
				if err := os.WriteFile(path, []byte("prior"), 0600); err != nil {
					t.Fatal(err)
				}
				code, _, msg := runStatusCommand(t, "map", "code", "-session", dir, "-repo", repo, "-out", path)
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if same {
					if code != 2 || !strings.Contains(msg, "-out must not be inside") || string(data) != "prior" {
						t.Errorf("%s accepted a session alias: exit %d", filepath.Base(dest), code)
					}
				} else if code != 0 || !strings.Contains(string(data), "testimony-coderefs/v1") {
					t.Errorf("%s rejected a separate folder: exit %d", filepath.Base(dest), code)
				}
			}
		})
	}
}

func TestMapOutputMissingSessionIsAReadError(t *testing.T) {
	root := t.TempDir()
	out := filepath.Join(root, "request.md")
	code, _, msg := runStatusCommand(t, "map", "code", "-session", filepath.Join(root, "missing"), "-repo", root, "-out", out)
	if code != 1 || !strings.Contains(msg, session.ManifestFile) {
		t.Errorf("missing session exit %d: %q", code, msg)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("created a document for a missing session")
	}
}
