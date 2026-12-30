package cast

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
)

func TestEncodeRecordMatchesWriteJSONL(t *testing.T) {
	rec := timeline.Interaction{T: testT0, Kind: OutputKind, Text: "a <b> & c\r\n"}
	dir := newSession(t, testT0)
	c := run(t, 0, out(0, rec.Text), out(0, rec.Text))
	if _, err := c.rewriteInteractions(dir, dir, "session.cast"); err != nil {
		t.Fatal(err)
	}
	lines := readLines(t, filepath.Join(dir, session.InteractionsFile))
	if len(lines) != 2 || lines[0] != lines[1] {
		t.Fatalf("expected two identical records, got %q", lines)
	}
	line := lines[0]
	// HTML escaping is off, matching session.WriteJSONL, so a literal <, >, or &
	// stays one byte rather than inflating to a six-byte escape.
	if !strings.Contains(line, "a <b> & c") {
		t.Errorf("encodeRecord escaped HTML: %s", line)
	}
	n, err := session.EncodedLen(rec)
	if err != nil {
		t.Fatal(err)
	}
	if len(line)+1 != n {
		t.Errorf("encodeRecord wrote %d bytes, session.EncodedLen measures %d", len(line)+1, n)
	}
}

// TestRewriteTerminatesAnUnterminatedFinalLine is the one byte this rewrite
// changes: without the newline the first imported record would be appended onto
// a malformed final line and neither would survive a read back.
func TestRewriteTerminatesAnUnterminatedFinalLine(t *testing.T) {
	dir := newSession(t, testT0)
	path := filepath.Join(dir, session.InteractionsFile)
	foreign := `{"t":1784300419200,"kind":"click"}`
	if err := os.WriteFile(path, []byte(foreign), 0o644); err != nil {
		t.Fatal(err)
	}
	c := run(t, 0, out(0, "out\r\n"))
	if _, err := c.rewriteInteractions(dir, dir, "session.cast"); err != nil {
		t.Fatalf("rewriteInteractions: %v", err)
	}
	lines := readLines(t, path)
	if len(lines) != 2 || lines[0] != foreign {
		t.Fatalf("lines = %q, want the foreign line kept and the record appended", lines)
	}
}

func TestRewriteRefusesOverlongExistingLine(t *testing.T) {
	dir := newSession(t, testT0)
	path := filepath.Join(dir, session.InteractionsFile)
	long := `{"t":1784300419200,"kind":"click","text":"` + strings.Repeat("x", session.MaxJSONLLine) + `"}`
	if err := os.WriteFile(path, []byte(long+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := run(t, 0, out(0, "out\r\n"))
	_, err := c.rewriteInteractions(dir, dir, "session.cast")
	if err == nil || !strings.Contains(err.Error(), "line exceeds") {
		t.Fatalf("error = %v, want an over-long-line refusal", err)
	}
	// The refusal is before the write, so the file is as it was.
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != long+"\n" {
		t.Error("the refused rewrite changed interactions.jsonl")
	}
}

func TestCommitCastRenamesIntoPlace(t *testing.T) {
	dir := newSession(t, testT0)
	src := writeCast(t, `{"version":2}`, `[0,"o","test"]`)
	target := filepath.Join(dir, session.TerminalCastFile)
	var staged os.FileInfo
	checkStage := onImportLog(func() {
		if staged != nil {
			return
		}
		if _, err := os.Stat(target); !os.IsNotExist(err) {
			t.Error("archive already committed during scan")
		}
		path := stagedArchive(t, dir)
		var err error
		if staged, err = os.Stat(path); err != nil {
			t.Fatal(err)
		}
	})
	if _, err := Run(Options{SessionDir: dir, Cast: src, Log: checkStage}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(target)
	if err != nil || staged == nil || !os.SameFile(staged, info) {
		t.Errorf("staged file not renamed to %s: %v", session.TerminalCastFile, err)
	}
}
