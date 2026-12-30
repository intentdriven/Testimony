package session

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

// CheckPending keeps an interactive answer from overriding a decision made
// while the prompt was open. Compare raw IDs, as the effective statuses do.
// Explicit corrections pass no pending ID.
func CheckPending(file, pending, decided string) error {
	if pending != "" && pending == decided {
		return fmt.Errorf("%s already has a decision in %s; check it before correcting by ID", SafeText(pending), filepath.Base(file))
	}
	return nil
}

// LoadReviewRecords checks a file of drafts or references against the session
// whose findings they name. IDs restart in each study. Standalone review may
// have no manifest, and older records may omit their session ID.
func LoadReviewRecords[P, D any](dir, file string, man Manifest, parse func(io.Reader, string) ([]P, []D, error), identify func(*P) (string, string)) ([]P, []D, error) {
	path := filepath.Join(dir, file)
	f, err := OpenFileNoFollowRead(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	proposals, decisions, err := parse(f, path)
	if err != nil {
		return nil, nil, err
	}
	if man.Session == "" && len(proposals) > 0 {
		man, err = LoadManifest(dir)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, nil, err
		}
	}
	want := SafeText(man.Session)
	for i := range proposals {
		id, study := identify(&proposals[i])
		if study != "" && want != "" && SafeText(study) != want {
			return nil, nil, fmt.Errorf("%s: %q belongs to session %q, not %q in %s", file, SafeText(id), SafeText(study), want, ManifestFile)
		}
	}
	return proposals, decisions, nil
}

// DecodeReviewRecord reads proposals and their decisions in one pass. The
// caller supplies a reusable row embedding both kinds. Clear the entire row
// first so slices or pointers retained from an earlier line are never reused.
//
// A hand-edited row may have a field that means something only on the
// other kind. On a type mismatch, decode just the identifying fields and
// let the caller select the narrower destination. A nil destination leaves
// the caller to handle a missing field or a separate provenance record.
func DecodeReviewRecord[R, H any](line []byte, row *R, selectFields func(H) any) error {
	var zero R
	*row = zero
	err := json.Unmarshal(line, row)
	if _, mismatch := err.(*json.UnmarshalTypeError); !mismatch {
		return err
	}
	*row = zero
	var header H
	if err := json.Unmarshal(line, &header); err != nil {
		return err
	}
	if dst := selectFields(header); dst != nil {
		return json.Unmarshal(line, dst)
	}
	return nil
}

// EncodeRecords prepares the exact bytes for CommitRecords. A caller can
// supply a pre-encoded, size-checked header (the findings provenance).
// Labels and file-limit diagnostics belong to the caller. Continue checking
// every row on error, but never return a partial answer.
func EncodeRecords[T any](file string, rows []T, label func(int) string, overLimit func(int64, int) error, header ...[]byte) ([][]byte, []error) {
	records := make([][]byte, 0, len(header)+len(rows))
	var total int64
	for _, line := range header {
		total += int64(len(line) + 1)
		records = append(records, line)
	}
	var errs []error
	counted := 0
	for i, row := range rows {
		line, err := json.Marshal(row)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: cannot encode as JSON: %w", label(i), err))
			continue
		}
		n := int64(len(line) + 1)
		if n > MaxJSONLLine {
			errs = append(errs, fmt.Errorf("%s: encodes to %d bytes, exceeding the %d-byte %s line limit", label(i), n, MaxJSONLLine, file))
			continue
		}
		total += n
		counted++
		if total <= MaxJSONLBytes {
			records = append(records, line)
		}
	}
	if total > MaxJSONLBytes {
		errs = append(errs, overLimit(total, counted))
	}
	if len(errs) != 0 {
		return nil, errs
	}
	return records, nil
}

// Append is one record appended to a session JSONL file.
//
// Three session artefacts hold a machine record plus appended human records —
// findings.jsonl (findings plus verdicts), tests.jsonl (test drafts plus
// decisions), and refs.jsonl (code references plus decisions) — and all are
// appended to under the same hazards: a planted
// symlink or FIFO at the path, a concurrent writer racing the measure-then-write
// sequence, an unterminated last line that a blind append would fuse onto, a
// short write leaving a newline-less fragment, and the read-side size invariants
// every reader scans to. AppendRecord holds that logic once so the callers
// cannot drift apart; the vocabulary of each record family stays with its own
// package.
type Append struct {
	Path   string                                  // the file to append to
	Record []byte                                  // the encoded record, without its newline
	Label  string                                  // names the record in the line-limit error, e.g. "verdict for F-001"
	Kind   string                                  // names the record kind in the file-limit error, e.g. "verdict"
	Verify func(current io.Reader) error           // optional re-check of the file's contents, run under the lock
	Build  func(current io.Reader) ([]byte, error) // instead of Record, build from the locked file before measuring
}

func (a Append) checkLine() error {
	// Hold the record to MaxJSONLLine, the shared read-side invariant every JSONL
	// writer respects. A record carries caller-supplied text verbatim, and in an
	// exchanged or hand-edited file that text can be just under the scanner cap —
	// small enough that the existing lines load, large enough that this record's
	// own framing tips its line over it. Appending it would durably brick the
	// human-decision history these files exist to protect: every later load would
	// fail with "token too long".
	//
	// Check supplied records before opening a file so a missing file
	// cannot mask a size error. Check built records as soon as they exist.
	if len(a.Record)+1 > MaxJSONLLine {
		return fmt.Errorf("%s encodes to %d bytes, over the %d-byte %s line limit",
			a.Label, len(a.Record)+1, MaxJSONLLine, filepath.Base(a.Path))
	}
	return nil
}

// AppendRecord appends one line without modifying existing records.
// A caller supplies Record or builds it from the current file under lock.
//
// It opens a.Path under the no-follow guard (O_APPEND|O_RDWR, so a planted
// symlink or non-regular file is refused rather than followed or blocked on) and
// takes an exclusive advisory lock across the whole probe → verify → write →
// rollback sequence. Two appenders to one session's file would otherwise race: A
// measures the end, B appends a full record past it, A's write fails part-way
// (ENOSPC — the case the rollback exists for), and A's truncate then cuts the
// file back below B's committed record, deleting it. The lock closes that
// window, so the length A rolls back to is the true end before A's own bytes.
//
// It checks supplied records before opening the file and built records
// before measuring the new file size. It runs a.Verify under the lock,
// frames the record with a leading newline when the file does not already end in
// one, writes it, truncates back to the pre-write length on a short write, and
// returns the Close error so a record is never reported written when its bytes
// did not reach disk (write-back deferred to close on NFS or a full device).
//
// a.Label and a.Kind name the record in the two size errors, so each caller's
// message reads in its own vocabulary; the file is named by a.Path's base.
func AppendRecord(a Append) error {
	name := filepath.Base(a.Path)
	if a.Build == nil {
		if err := a.checkLine(); err != nil {
			return err
		}
	}
	// O_RDWR rather than O_WRONLY because the record cannot be framed correctly
	// without first reading the byte already at the end of the file.
	f, err := lockRecords(a.Path, os.O_APPEND|os.O_RDWR)
	if err != nil {
		return err
	}
	// Measure the exact framing under the append lock. An unterminated
	// final line needs a separator that counts against both size limits.
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	if a.Build != nil {
		a.Record, err = a.Build(io.NewSectionReader(f, 0, info.Size()))
		if err == nil {
			err = a.checkLine()
		}
		if err != nil {
			f.Close()
			return err
		}
	}
	addSeparator, err := checkFraming(f, info.Size(), a)
	if err != nil {
		f.Close()
		return fmt.Errorf("%s: %w", name, err)
	}
	// Verify re-reads the file the caller is about to append to, under the same
	// lock, so the record is still the one the operator decided on: a caller that
	// snapshots the file and then blocks on a human can have a concurrent
	// truncate-and-rewrite slide different content under the same ids in that gap.
	// The reader is a SectionReader over ReadAt, which leaves the file offset
	// untouched, and the descriptor is O_APPEND, so the write below still lands at
	// the true end of file.
	if a.Verify != nil {
		if err := a.Verify(io.NewSectionReader(f, 0, info.Size())); err != nil {
			f.Close()
			return err
		}
	}
	rec := make([]byte, 0, len(a.Record)+2)
	if addSeparator {
		rec = append(rec, '\n')
	}
	rec = append(rec, a.Record...)
	rec = append(rec, '\n')
	if err := writeRecord(f, rec); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// checkFraming budgets the exact bytes to append and reports whether
// the record needs a leading newline. Only an unterminated file of at
// least one full line needs a tail scan.
func checkFraming(f io.ReaderAt, end int64, a Append) (bool, error) {
	if end == 0 {
		return false, nil
	}
	var last [1]byte
	if _, err := f.ReadAt(last[:], end-1); err != nil {
		return false, err
	}
	size := len(a.Record) + 1
	separator := last[0] != '\n'
	if separator {
		size++
	}
	if end > MaxJSONLBytes-int64(size) {
		return false, fmt.Errorf("file is %d bytes; appending this %s would push it past the %d-byte JSONL file limit; refusing to write a session no command could read back",
			end, a.Kind, MaxJSONLBytes)
	}
	if separator && end >= MaxJSONLLine {
		// Most unterminated files end in a short record. Walk backward
		// only as far as its delimiter, excluding the last byte just read.
		var block [4096]byte
		limit := end - MaxJSONLLine
		for pos := end - 1; pos > limit; {
			n := min(int64(len(block)), pos-limit)
			pos -= n
			if _, err := f.ReadAt(block[:n], pos); err != nil {
				return false, err
			}
			if bytes.IndexByte(block[:n], '\n') >= 0 {
				return true, nil
			}
		}
		return false, fmt.Errorf("adding a newline would exceed the %d-byte JSONL line limit", MaxJSONLLine)
	}
	return separator, nil
}

// appendFile is the subset of *os.File that writeRecord needs; a fake satisfies
// it in tests to exercise the partial-write rollback.
type appendFile interface {
	io.Writer
	Seek(offset int64, whence int) (int64, error)
	Truncate(size int64) error
}

// writeRecord appends one framed record. A full disk can leave a
// truncated, newline-less fragment behind. That fragment would fuse with the next
// successful write into one malformed physical line and make the whole file
// unparseable. So on any write error the file is truncated back to the length it
// had immediately before the write.
func writeRecord(f appendFile, rec []byte) error {
	before, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}
	if _, err := f.Write(rec); err != nil {
		// Best-effort roll back any partial bytes; surface the original error.
		f.Truncate(before)
		return err
	}
	return nil
}

// HoldsRecordKind checks the locked file for human decisions, including
// those with an unrecognized verdict. Scan one bounded line at a time,
// even past the normal total limit: operators must be able to replace an
// oversized machine answer while preserving any decisions at the end.
func HoldsRecordKind(current io.Reader, path, kind string) (bool, error) {
	// A decision check often sees just a few records, or an empty reader.
	sc := newLineScanner(current, MaxJSONLLine, 0, 4096)
	for sc.Scan() {
		if len(bytes.TrimSpace(sc.Bytes())) == 0 {
			continue
		}
		var probe struct {
			Kind string `json:"kind"`
		}
		if err := json.Unmarshal(sc.Bytes(), &probe); err != nil {
			return false, fmt.Errorf("%s: %w", path, err)
		}
		if probe.Kind == kind {
			return true, nil
		}
	}
	if err := sc.Err(); err != nil {
		return false, fmt.Errorf("%s: %w", path, err)
	}
	return false, nil
}

// RecordSource pins the file used to validate a proposed answer. Keep its
// identity during a slow upload or stdin read, without locking out writers.
type RecordSource struct {
	*os.File
	before os.FileInfo
}

func OpenRecordSource(path string) (*RecordSource, error) {
	f, info, err := openNoFollow(path, os.O_RDONLY, 0, "read")
	if err != nil {
		return nil, err
	}
	return &RecordSource{File: f, before: info}, nil
}

// ErrSourceChanged means a merge or review invalidated an in-flight answer.
var ErrSourceChanged = errors.New("evidence changed while reading the answer")

// LockReviewRead keeps an appendable review file stable while reading.
// The caller closes the file or unlocks it before a slow transfer.
func LockReviewRead(f *os.File) error {
	err := syscall.Flock(int(f.Fd()), syscall.LOCK_SH|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return ErrSessionBusy
	}
	return err
}

// The pipeline lock protects timeline replacements. Reviews can also append
// verdicts in place. Pin that prefix with a shared lock through publication.
// Never wait for a second record lock. The two names could even be hard links.
func (s *RecordSource) check() error {
	if s.before.Name() == FindingsFile {
		if err := LockReviewRead(s.File); err != nil {
			return err
		}
	}
	now, err := os.Lstat(s.Name())
	if err != nil || !os.SameFile(s.before, now) || s.before.Size() != now.Size() || !s.before.ModTime().Equal(now.ModTime()) {
		return fmt.Errorf("%w. Check %s and try again", ErrSourceChanged, s.before.Name())
	}
	return nil
}

// Commit is a whole-file replacement of a session JSONL file.
type Commit struct {
	Path    string                        // the file to replace
	Source  *RecordSource                 // validation input, closed by the caller after commit
	Records [][]byte                      // each encoded record, without its newline
	Guard   func(current io.Reader) error // refuse the replacement by returning an error
}

// lockRecords locks the current file. A writer can open the old file and
// wait on its lock while another writer atomically replaces it. In that
// case reopen the replacement before checking or appending a decision.
func lockRecords(path string, flags int) (*os.File, error) {
	for {
		f, err := OpenFileNoFollow(path, flags, 0)
		if err != nil {
			return nil, err
		}
		if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
			f.Close()
			return nil, err
		}
		locked, err := f.Stat()
		if err != nil {
			f.Close()
			return nil, err
		}
		current, err := os.Lstat(path)
		if err != nil {
			f.Close()
			return nil, err
		}
		if os.SameFile(locked, current) {
			return f, nil
		}
		f.Close()
	}
}

// CommitRecords checks for human decisions under the same lock as
// AppendRecord. Stage the entire answer before replacing the file so that
// a short write, close error or concurrent read cannot lose prior records.
// Callers check the size limits while they still have each record's ID.
func CommitRecords(c Commit) error {
	// First creation has no target to lock. Replacements also need the
	// directory lock so a merge cannot race the final source check.
	dir, err := LockPipeline(filepath.Dir(c.Path))
	if err != nil {
		return err
	}
	defer dir.Close()
	f, err := lockRecords(c.Path, os.O_RDWR)
	if os.IsNotExist(err) {
		return commitUnderLock(c, bytes.NewReader(nil))
	}
	if err != nil {
		return err
	}
	defer f.Close()
	return commitUnderLock(c, f)
}

func commitUnderLock(c Commit, current io.Reader) error {
	if c.Source != nil {
		if err := c.Source.check(); err != nil {
			return err
		}
	}
	if c.Guard != nil {
		if err := c.Guard(current); err != nil {
			return err
		}
	}
	err := writeAtomic(c.Path, 0o644, func(dst io.Writer) error {
		w := recordBuffer(dst, len(c.Records))
		for _, record := range c.Records {
			if _, err := w.Write(record); err != nil {
				return err
			}
			if err := w.WriteByte('\n'); err != nil {
				return err
			}
		}
		return w.Flush()
	})
	if err != nil {
		return fmt.Errorf("write %s: %w", filepath.Base(c.Path), err)
	}
	return nil
}
