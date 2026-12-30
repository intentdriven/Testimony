package session

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// shortWriteFile is an appendFile whose Write persists a prefix and then errors,
// standing in for a full disk (write(2) fills the remaining space, returns a
// short count, and the next write returns ENOSPC — os.File.Write persists the
// truncated prefix before returning the error). Seek always reports the current
// length, so it also stands in for the O_APPEND descriptor writeRecord holds.
type shortWriteFile struct {
	buf  []byte
	fail bool // when true, Write keeps only a prefix then returns an error
}

func (f *shortWriteFile) Seek(offset int64, whence int) (int64, error) {
	return int64(len(f.buf)), nil
}

func (f *shortWriteFile) Truncate(size int64) error {
	f.buf = f.buf[:size]
	return nil
}

func (f *shortWriteFile) Write(p []byte) (int, error) {
	if f.fail {
		half := len(p) / 2
		f.buf = append(f.buf, p[:half]...)
		return half, errors.New("no space left on device")
	}
	f.buf = append(f.buf, p...)
	return len(p), nil
}

// TestWriteRecordRollsBackPartialWrite is the ENOSPC regression on the append
// path (moved here from internal/review with the primitive it exercises): a short
// write that persists a newline-less prefix must be truncated away, so the file
// never retains a partial line that would fuse with the next record into one
// malformed physical record and make the whole file — the human-decision record
// the append path exists to protect — unparseable to every reader.
func TestWriteRecordRollsBackPartialWrite(t *testing.T) {
	f := &shortWriteFile{}
	first := []byte(`{"kind":"verdict","finding":"F-001","verdict":"confirmed","at":"2026-07-17"}`)
	if err := writeRecord(f, append(first, '\n')); err != nil {
		t.Fatalf("first record: %v", err)
	}
	good := string(f.buf)

	f.fail = true
	second := []byte(`{"kind":"verdict","finding":"F-002","verdict":"rejected","at":"2026-07-17"}`)
	if err := writeRecord(f, append(second, '\n')); err == nil {
		t.Fatalf("expected a write error on a full disk")
	}
	if string(f.buf) != good {
		t.Fatalf("partial line survived: file is %q, want the clean prefix %q", f.buf, good)
	}
	if !strings.HasSuffix(string(f.buf), "\n") {
		t.Fatalf("file does not end on a newline: %q", f.buf)
	}

	// The rolled-back file still parses one record per line, so a later record
	// lands cleanly rather than fusing onto a fragment.
	f.fail = false
	if err := writeRecord(f, append(second, '\n')); err != nil {
		t.Fatalf("record after rollback: %v", err)
	}
	lines := strings.Split(strings.TrimRight(string(f.buf), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2: %q", len(lines), f.buf)
	}
}

// Exercise rollback against real files for both an initial and a replacement write.
func TestCommitRecordsKeepsPriorFileOnWriteError(t *testing.T) {
	// Restrict just the child process to a small file. The real file write
	// fails partway through a replacement, as it would on a full disk.
	if os.Getenv("TESTIMONY_LIMIT_RECORD_WRITE") != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestCommitRecordsKeepsPriorFileOnWriteError$")
		cmd.Env = append(os.Environ(), "TESTIMONY_LIMIT_RECORD_WRITE=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("bounded write: %v\n%s", err, out)
		}
		return
	}
	const prior = "{\"id\":\"F-001\"}\n"
	dir, path := appendFixture(t, prior)
	var limit syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
		t.Fatal(err)
	}
	signal.Ignore(syscall.SIGXFSZ)
	bounded := limit
	bounded.Cur = 512
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &bounded); err != nil {
		t.Fatal(err)
	}
	// The test process still needs to write its coverage data on exit.
	defer func() {
		if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
			t.Errorf("restore file size limit: %v", err)
		}
	}()
	for _, target := range []string{path, filepath.Join(dir, TestsFile)} {
		err := CommitRecords(Commit{Path: target, Records: [][]byte{bytes.Repeat([]byte("x"), 2048)}})
		if !errors.Is(err, syscall.EFBIG) {
			t.Fatalf("expected a file size error, got %v", err)
		}
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != prior {
		t.Errorf("previous findings lost: %q, %v", b, err)
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 1 {
		t.Errorf("incomplete output left behind: %v, %v", files, err)
	}
}

func TestGuardChecksDecisionsPastNormalReadLimit(t *testing.T) {
	// A machine answer over the normal total can still be replaced. The
	// same file with a verdict at the end must remain protected.
	line := strings.Repeat(" ", 65535) + "\n"
	pad := strings.Repeat(line, MaxJSONLBytes/len(line)+1)
	for _, verdict := range []bool{false, true} {
		input := io.Reader(strings.NewReader(pad))
		if verdict {
			input = io.MultiReader(input, strings.NewReader(`{"kind":"verdict","verdict":"unknown"}`))
		}
		held, err := HoldsRecordKind(input, FindingsFile, "verdict")
		if err != nil || held != verdict {
			t.Errorf("verdict present=%v: guard returned %v, %v", verdict, held, err)
		}
	}
}

func TestCommitRecordsPreservesOpenReaderSnapshot(t *testing.T) {
	const prior = "first\nsecond\n"
	_, path := appendFixture(t, prior)
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := CommitRecords(Commit{Path: path, Records: [][]byte{[]byte("new")}}); err != nil {
		t.Fatal(err)
	}
	if b, err := io.ReadAll(f); err != nil || string(b) != prior {
		t.Fatalf("open reader lost its snapshot: %q, %v", b, err)
	}
}

func TestRecordWritersReopenAfterWaitingForReplacement(t *testing.T) {
	for _, op := range []string{"append", "commit"} {
		t.Run(op, func(t *testing.T) {
			_, path := appendFixture(t, "first\n")
			lock, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer lock.Close()
			if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
				t.Fatal(err)
			}
			check := func(r io.Reader) error {
				got, err := io.ReadAll(r)
				if err == nil && string(got) != "second\n" {
					return fmt.Errorf("checked obsolete file %q", got)
				}
				return err
			}
			done := make(chan error, 1)
			go func() {
				if op == "append" {
					done <- AppendRecord(Append{Path: path, Record: []byte("third"), Verify: check})
				} else {
					done <- CommitRecords(Commit{Path: path, Records: [][]byte{[]byte("third")}, Guard: check})
				}
			}()
			select {
			case err := <-done:
				t.Fatalf("writer ignored the lock: %v", err)
			case <-time.After(100 * time.Millisecond):
			}
			if err := WriteFileAtomicNoFollow(path, []byte("second\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := lock.Close(); err != nil {
				t.Fatal(err)
			}
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			want := "third\n"
			if op == "append" {
				want = "second\nthird\n"
			}
			if got, err := os.ReadFile(path); err != nil || string(got) != want {
				t.Fatalf("current records: %q, %v", got, err)
			}
		})
	}
}

func appendFixture(t *testing.T, contents string) (dir, path string) {
	t.Helper()
	dir = t.TempDir()
	path = filepath.Join(dir, FindingsFile)
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("seed write: %v", err)
	}
	return dir, path
}

// TestAppendRecordFramesUnterminatedFile is the fused-line regression: a session
// JSONL file that does not end in a newline (hand edited, produced by another
// tool, or left short by a crash) must not have the new record appended onto its
// final line, which would make one physical line hold two JSON objects and the
// whole file unparseable.
func TestAppendRecordFramesUnterminatedFile(t *testing.T) {
	_, path := appendFixture(t, `{"id":"F-001"}`) // no trailing newline
	rec := []byte(`{"kind":"verdict","finding":"F-001"}`)
	if err := AppendRecord(Append{Path: path, Record: rec, Label: "verdict for F-001", Kind: "verdict"}); err != nil {
		t.Fatalf("AppendRecord: %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	want := `{"id":"F-001"}` + "\n" + string(rec) + "\n"
	if string(got) != want {
		t.Fatalf("framing wrong:\n got %q\nwant %q", got, want)
	}
}

func TestAppendRecordChecksActualFraming(t *testing.T) {
	rec := []byte(`{}`)
	t.Run("already terminated at file limit", func(t *testing.T) {
		block := strings.Repeat(" ", MaxJSONLLine-1) + "\n"
		seed := strings.Repeat(block, MaxJSONLBytes/MaxJSONLLine)[len(rec)+1:]
		_, path := appendFixture(t, seed)
		if err := AppendRecord(Append{Path: path, Record: rec}); err != nil {
			t.Fatalf("append exactly at file limit: %v", err)
		}
		got, err := ReadJSONL[any](path)
		if err != nil || len(got) != 1 {
			t.Fatalf("records after append: %d, %v", len(got), err)
		}
	})
	t.Run("unterminated at line limit", func(t *testing.T) {
		seed := "{}" + strings.Repeat(" ", MaxJSONLLine-2)
		_, path := appendFixture(t, seed)
		if err := AppendRecord(Append{Path: path, Record: rec}); err == nil || !strings.Contains(err.Error(), "line limit") {
			t.Errorf("want refusal to overrun previous line, got %v", err)
		}
		if data, err := os.ReadFile(path); err != nil || string(data) != seed {
			t.Errorf("previous record changed on refusal: %v", err)
		}
	})
}

// TestAppendRecordRefusesOversizedLine holds the appended record to
// MaxJSONLLine, the read-side invariant every reader scans to. The refusal is
// pre-write and, since an unwritable record is a fact about the record alone,
// pre-open: the file need not exist for the caller to hear which limit was
// crossed.
func TestAppendRecordRefusesOversizedLine(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, FindingsFile)
	rec := make([]byte, MaxJSONLLine)
	err := AppendRecord(Append{Path: path, Record: rec, Label: "verdict for F-001", Kind: "verdict"})
	if err == nil || !strings.Contains(err.Error(), "line limit") {
		t.Fatalf("expected an over-limit refusal, got %v", err)
	}
	if !strings.Contains(err.Error(), "verdict for F-001") {
		t.Fatalf("refusal does not carry the caller's label: %v", err)
	}
	if !strings.Contains(err.Error(), FindingsFile) {
		t.Fatalf("refusal does not name the file: %v", err)
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Fatalf("the refusal created %s; want no write at all", path)
	}
}

// TestAppendRecordRefusesOversizedTotal is the write-side twin of ReadJSONL's
// total-size cap: a file written by an ingest step can legally sit right at
// MaxJSONLBytes, and appending even one small record would push it past the cap,
// durably bricking every record already in it.
func TestAppendRecordRefusesOversizedTotal(t *testing.T) {
	pad := strings.Repeat("x", MaxJSONLBytes-20) + "\n"
	_, path := appendFixture(t, pad)
	rec := []byte(`{"kind":"verdict","finding":"F-001"}`)
	err := AppendRecord(Append{Path: path, Record: rec, Label: "verdict for F-001", Kind: "verdict"})
	if err == nil || !strings.Contains(err.Error(), "JSONL file limit") {
		t.Fatalf("expected an over-total refusal naming the JSONL file limit, got %v", err)
	}
	if !strings.Contains(err.Error(), "appending this verdict") {
		t.Fatalf("refusal does not carry the caller's record kind: %v", err)
	}
	got, rerr := os.ReadFile(path)
	if rerr != nil {
		t.Fatalf("read: %v", rerr)
	}
	if string(got) != pad {
		t.Fatalf("the file was modified despite the refusal")
	}
}

// TestAppendRecordVerifyRefusalWritesNothing covers the Verify seam: the closure
// runs under the append lock, over the file's current contents, and an error from
// it refuses the append outright. That is how a caller confirms the record still
// targets what the operator decided on after a concurrent rewrite.
func TestAppendRecordVerifyRefusalWritesNothing(t *testing.T) {
	const seed = `{"id":"F-001"}` + "\n"
	_, path := appendFixture(t, seed)

	var saw []byte
	refusal := errors.New("the target changed since review started")
	err := AppendRecord(Append{
		Path:   path,
		Record: []byte(`{"kind":"verdict","finding":"F-001"}`),
		Label:  "verdict for F-001",
		Kind:   "verdict",
		Verify: func(current io.Reader) error {
			b, rerr := io.ReadAll(current)
			if rerr != nil {
				return rerr
			}
			saw = b
			return refusal
		},
	})
	if !errors.Is(err, refusal) {
		t.Fatalf("AppendRecord: got %v, want the Verify refusal", err)
	}
	if string(saw) != seed {
		t.Fatalf("Verify saw %q, want the file's current contents %q", saw, seed)
	}
	got, rerr := os.ReadFile(path)
	if rerr != nil {
		t.Fatalf("read: %v", rerr)
	}
	if string(got) != seed {
		t.Fatalf("a refused append still wrote: %q", got)
	}
}

// TestCommitRecordsReplacesContents replaces any prior content with one record per line.
func TestCommitRecordsReplacesContents(t *testing.T) {
	_, path := appendFixture(t, "stale\nlines\nthat must go\n")
	err := CommitRecords(Commit{
		Path:    path,
		Records: [][]byte{[]byte(`{"id":"F-001"}`), []byte(`{"id":"F-002"}`)},
	})
	if err != nil {
		t.Fatalf("CommitRecords: %v", err)
	}
	got, rerr := os.ReadFile(path)
	if rerr != nil {
		t.Fatalf("read: %v", rerr)
	}
	want := `{"id":"F-001"}` + "\n" + `{"id":"F-002"}` + "\n"
	if string(got) != want {
		t.Fatalf("commit wrote %q, want %q", got, want)
	}
}

// TestCommitRecordsGuardRefusalLeavesFileIntact is the protected-record
// regression: the guard reads the file's current contents before anything is
// truncated, and returning an error from it must leave every prior byte in place.
func TestCommitRecordsGuardRefusalLeavesFileIntact(t *testing.T) {
	const seed = `{"id":"F-001"}` + "\n" + `{"kind":"verdict","finding":"F-001"}` + "\n"
	_, path := appendFixture(t, seed)

	err := CommitRecords(Commit{
		Path:    path,
		Records: [][]byte{[]byte(`{"id":"F-009"}`)},
		Guard: func(current io.Reader) error {
			b, rerr := io.ReadAll(current)
			if rerr != nil {
				return rerr
			}
			if bytes.Contains(b, []byte(`"kind":"verdict"`)) {
				return fmt.Errorf("refusing to overwrite %s: it already holds verdict records", FindingsFile)
			}
			return nil
		},
	})
	if err == nil || !strings.Contains(err.Error(), "refusing to overwrite") {
		t.Fatalf("expected the guard refusal, got %v", err)
	}
	got, rerr := os.ReadFile(path)
	if rerr != nil {
		t.Fatalf("read: %v", rerr)
	}
	if string(got) != seed {
		t.Fatalf("a refused commit still rewrote the file: %q", got)
	}
}

// TestCommitRecordsRefusesSymlink is the arbitrary-file-truncation regression: a
// session artefact planted as a symlink must not be followed out of the session
// directory.
func TestCommitRecordsRefusesSymlink(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "victim")
	if err := os.WriteFile(outside, []byte("original\n"), 0o600); err != nil {
		t.Fatalf("seed victim: %v", err)
	}
	path := filepath.Join(dir, FindingsFile)
	if err := os.Symlink(outside, path); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	if err := CommitRecords(Commit{Path: path, Records: [][]byte{[]byte(`{"id":"F-001"}`)}}); err == nil {
		t.Fatal("CommitRecords followed a symlink; want refusal")
	}
	if b, _ := os.ReadFile(outside); string(b) != "original\n" {
		t.Fatalf("victim file rewritten through symlink: %q", b)
	}
}

func TestBuildAppendUsesLockedFileAndChecksLimits(t *testing.T) {
	path := filepath.Join(t.TempDir(), FindingsFile)
	const original = "first"
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	build := func(data string, failure error) error {
		return AppendRecord(Append{
			Path: path, Label: "decision", Kind: "verdict",
			Build: func(current io.Reader) ([]byte, error) {
				got, err := io.ReadAll(current)
				if err != nil || string(got) != original {
					t.Fatalf("unexpected locked input %q, %v", got, err)
				}
				return []byte(data), failure
			},
		})
	}
	refused := errors.New("changed evidence")
	if err := build("refused", refused); !errors.Is(err, refused) {
		t.Fatalf("refusal: %v", err)
	}
	if err := build(strings.Repeat("x", MaxJSONLLine), nil); err == nil || !strings.Contains(err.Error(), "line limit") {
		t.Fatalf("built record over line limit: %v", err)
	}
	if err := build("next", nil); err != nil {
		t.Fatalf("append after refusal: %v", err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "first\nnext\n" {
		t.Errorf("unexpected framing or earlier write: %d bytes, %v", len(got), err)
	}
}
