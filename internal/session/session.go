// Package session defines the on-disk layout of a testimony session and
// helpers for reading and writing its artefacts.
//
// A session directory contains (see docs/reference/session-directory.md):
//
//	manifest.json       session metadata, including t0_epoch_ms
//	audio.wav           16 kHz mono ASR input (local only)
//	audio.offset.json   audio→session offset for an external recording (local only)
//	screen.mp4          screen recording (local only; -video capture)
//	events.rrweb.jsonl  raw rrweb events (archival; web sessions only)
//	terminal.cast       raw asciicast (archival; written by import; local only)
//	interactions.jsonl  normalised interaction events (epoch ms)
//	transcript.jsonl    word-aligned utterances (session-relative seconds)
//	timeline.jsonl      merged, session-relative timeline
//	findings.jsonl      analysis findings + appended verdicts
//	tests.jsonl         regression-test drafts + appended decisions
//	report.md           human-readable session report
package session

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode"
)

// Manifest describes a capture session. t0_epoch_ms anchors all
// session-relative times: relative_seconds = (epoch_ms - t0_epoch_ms) / 1000.
type Manifest struct {
	Session     string   `json:"session"`
	App         string   `json:"app,omitempty"`
	Commit      string   `json:"commit,omitempty"`
	Participant string   `json:"participant,omitempty"`
	T0EpochMS   int64    `json:"t0_epoch_ms"`
	Tasks       []string `json:"tasks,omitempty"`
	Notes       string   `json:"notes,omitempty"`
}

// Well-known file names inside a session directory.
const (
	ManifestFile     = "manifest.json"
	AudioFile        = "audio.wav"
	AudioOffsetFile  = "audio.offset.json"
	ScreenFile       = "screen.mp4"
	ScreenWebMFile   = "screen.webm"
	RawEventsFile    = "events.rrweb.jsonl"
	TerminalCastFile = "terminal.cast"
	InteractionsFile = "interactions.jsonl"
	TranscriptFile   = "transcript.jsonl"
	TimelineFile     = "timeline.jsonl"
	FindingsFile     = "findings.jsonl"
	TestsFile        = "tests.jsonl"
	RefsFile         = "refs.jsonl"
	ReportFile       = "report.md"
)

// MediaPath keeps local names like -draft.wav or 10:30.m4a from being
// parsed as options or URLs. Do not clean user paths across symlinks.
func MediaPath(path string) string {
	first, _, _ := strings.Cut(path, "/")
	if strings.HasPrefix(first, "-") || strings.Contains(first, ":") {
		return "./" + path
	}
	return path
}

// HasFile reports whether a session contains a regular file with this
// name. A reference in a report must not follow a file outside the session.
func HasFile(dir, name string) bool {
	fi, err := os.Lstat(filepath.Join(dir, name))
	return err == nil && fi.Mode().IsRegular()
}

// HasRecording reports whether a session has local media to reference
// even when there is no saved timeline.
func HasRecording(dir string) bool {
	return HasFile(dir, AudioFile) || HasFile(dir, ScreenFile) || HasFile(dir, ScreenWebMFile)
}

// dirLayout is the timestamped session-directory name format, derived from
// the capture start instant so the directory name and t0_epoch_ms agree.
const dirLayout = "2006-01-02_150405"

// PrepareRoot creates missing library directories privately. Existing
// directories keep the permissions chosen by their owner.
func PrepareRoot(root string) (string, error) {
	if err := os.MkdirAll(root, 0o700); err != nil {
		return "", err
	}
	return ResolveDir(root)
}

// ResolveDir handles a directory like link/.. before joining filenames.
// The filesystem visits the link first, whereas filepath.Join would
// remove both components without consulting it.
func ResolveDir(dir string) (string, error) {
	if strings.Contains(filepath.ToSlash(dir)+"/", "/../") {
		return filepath.EvalSymlinks(dir)
	}
	return dir, nil
}

// Create makes a fresh, timestamped session directory under outRoot and
// writes its manifest. The directory name and m.T0EpochMS are both derived
// from the single now instant, so t0 is a recorded fact rather than a
// recollection. Close the returned directory after capture to release the
// session lock. Its Name is the session path.
func Create(outRoot string, now time.Time, m Manifest) (*os.File, error) {
	outRoot, err := PrepareRoot(outRoot)
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(outRoot, now.Format(dirLayout))
	// os.Mkdir (not MkdirAll) fails with EEXIST if the directory already exists,
	// so two captures starting within the same second-granularity instant cannot
	// silently resolve to — and share — one directory. Reusing it would clobber
	// the first session's manifest (its t0 anchor) and conflate the two sessions'
	// append-only streams and capture files.
	if err := os.Mkdir(dir, 0o700); err != nil {
		return nil, err
	}
	// Lock before the manifest exists so no pipeline command can see a
	// usable session until we hold the lock for both live streams.
	lock, err := LockPipeline(dir)
	if err != nil {
		os.Remove(dir)
		return nil, err
	}
	m.Session = filepath.Base(dir)
	m.T0EpochMS = now.UnixMilli()
	if err := SaveManifest(dir, m); err != nil {
		lock.Close()
		os.RemoveAll(dir)
		return nil, err
	}
	return lock, nil
}

// ErrNoT0 reports a manifest that carries no usable capture anchor. It is
// returned by Manifest.T0 and is worth matching with errors.Is when a caller
// wants to distinguish "this session cannot be placed on a wall clock" from an
// unreadable or malformed manifest.
var ErrNoT0 = errors.New("manifest is missing t0_epoch_ms")

// T0 returns the session's anchor instant in epoch milliseconds, or ErrNoT0
// when the manifest carries none. Every caller that converts epoch-ms times to
// session-relative ones — timeline.Merge, transcribe's audio-offset
// derivation — must obtain t0 through here rather than reading the field
// directly.
//
// The check is needed because T0EpochMS is a value-typed int64: a manifest that
// simply omits t0_epoch_ms decodes to 0, which is indistinguishable from a
// recorded zero and is then subtracted from real epoch-ms timestamps. That
// places every event about fifty-seven years into the session and writes a
// silently corrupt timeline — wrong, plausible-looking numbers, which is worse
// than a refusal, because a report built on them reads as evidence.
//
// Treating 0 as absent is safe rather than merely convenient: a genuine
// t0_epoch_ms of 0 is midnight on 1 January 1970, which is not a capture
// instant any recorder can produce. Create derives t0 from the same now that
// names the session directory, so every manifest this tool writes has one.
// Negative values are refused on the same reasoning — they anchor the session
// before the epoch, and no capture starts there.
//
// The check deliberately lives here and not in LoadManifest. Several consumers
// legitimately load a manifest they need no anchor from — report.Render works
// from an already session-relative timeline.jsonl, and analyze.EmitRequest
// reads only the app, participant, and task context — so refusing at load time
// would fail commands that have no use for t0 and no way to be wrong about it.
func (m Manifest) T0() (int64, error) {
	if m.T0EpochMS <= 0 {
		return 0, fmt.Errorf("%w (session %q); cannot place epoch-millisecond times on the session clock", ErrNoT0, m.Session)
	}
	return m.T0EpochMS, nil
}

// maxManifestBytes caps LoadManifest's read of manifest.json. A genuine manifest
// is a few hundred bytes; 1 MiB is generous for one carrying long notes or a big
// task list. The cap matters because manifest.json in an exchanged session is
// attacker-controllable (see Manifest.T0's threat note), and an attacker ships
// a multi-gigabyte manifest (a few KB once zipped) that any command loading it
// — merge, report, analyze, transcribe — would otherwise buffer into memory
// before parsing and drive the process into OOM. Every sibling reader of an
// untrusted session's JSONL files is bounded the same way: ReadJSONL caps both
// a line (MaxJSONLLine) and the whole file (MaxJSONLBytes), and
// analyze.ParseRecords — findings.jsonl's own scanner, not routed through
// ReadJSONL — carries the same pair of caps, as does drafttests.ParseRecords
// for tests.jsonl. The two ingest boundaries cap the untrusted answer they
// validate at MaxAnswerBytes, and the demo body caps what it accepts at capture
// time; neither reads a session's own JSONL files back.
const maxManifestBytes = 1 << 20 // 1 MiB

// LoadManifest reads manifest.json from dir.
func LoadManifest(dir string) (Manifest, error) {
	var m Manifest
	b, err := ReadFileNoFollow(filepath.Join(dir, ManifestFile), maxManifestBytes)
	if errors.Is(err, ErrFileTooLarge) {
		return m, fmt.Errorf("load manifest: %s exceeds %d bytes; refusing to read", ManifestFile, maxManifestBytes)
	}
	if err != nil {
		return m, fmt.Errorf("load manifest: %w", err)
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return m, fmt.Errorf("parse manifest: %w", err)
	}
	return m, nil
}

// SaveManifest writes manifest.json into dir.
func SaveManifest(dir string, m Manifest) error {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	// Refuse before writing rather than after: without this check, a manifest
	// built from long -task/-app text (or a hand-edited notes field) could
	// exceed maxManifestBytes and still be written successfully, only for
	// every later command that loads it
	// (merge, report, analyze, transcribe) to refuse the session for good — the
	// same write-before-read invariant WriteJSONL enforces for the other
	// session artefacts.
	if len(b) > maxManifestBytes {
		return fmt.Errorf("save manifest: %s would be %d bytes, over the %d-byte limit LoadManifest enforces; refusing to write a session no command could read back", ManifestFile, len(b), maxManifestBytes)
	}
	return WriteFileNoFollow(filepath.Join(dir, ManifestFile), b, 0o644)
}

// openNoFollow is the single symlink-and-regular-file guard shared by every
// session-artefact open, read or write. It opens path with O_NOFOLLOW, so a
// symlink planted at the final path component is refused rather than followed,
// and refuses any opened path that is not a regular file. A session directory is
// an exchange unit (a shared or downloaded session may be attacker-authored);
// without the symlink guard a planted symlink — e.g. a timeline.jsonl pointing
// at a private key file — would redirect a write to an arbitrary file outside
// the session directory, and without the regular-file guard a FIFO planted at
// the same path would hang the CLI in open(2) for ever: on the write side
// waiting for a reader that never arrives, and on the read side waiting for a
// writer that never arrives, so merge, report, or analyze never returns on a
// session the operator merely received.
//
// O_NONBLOCK is what makes the regular-file check reachable at all: opening a
// FIFO — for reading or for writing — normally blocks until the other end is
// present, but with O_NONBLOCK the open returns immediately (a read-only FIFO
// open succeeds at once; a write-only one fails with ENXIO), so fstat can then
// run and refuse it. It has no effect on the ordinary case, because opening a
// regular file never blocks and the flag does not alter subsequent reads or
// writes on one. flag is OR-ed with O_NOFOLLOW and O_NONBLOCK.
//
// verb ("read"/"write") is woven into the refusal messages so they name the
// direction; OpenFileNoFollow keeps verb="write" verbatim so callers and tests
// that assert "refusing to write ..." are undisturbed.
func openNoFollow(path string, flag int, perm os.FileMode, verb string) (*os.File, os.FileInfo, error) {
	f, err := os.OpenFile(path, flag|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, perm)
	if err != nil {
		if errors.Is(err, syscall.ELOOP) {
			return nil, nil, fmt.Errorf("refusing to %s %s: it is a symlink", verb, path)
		}
		return nil, nil, err
	}
	// Stat the descriptor rather than the path, so the answer describes the file
	// that was actually opened and cannot be swapped between the check and the
	// read or write.
	fi, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	if !fi.Mode().IsRegular() {
		f.Close()
		return nil, nil, fmt.Errorf("refusing to %s %s: it is not a regular file", verb, path)
	}
	return f, fi, nil
}

// OpenFileNoFollow opens path for writing under the shared openNoFollow guard,
// refusing a planted symlink or non-regular file (see openNoFollow for the full
// threat model). Callers pass the usual O_CREATE/O_TRUNC/O_APPEND/O_WRONLY set;
// O_NOFOLLOW and O_NONBLOCK are added by the guard.
func OpenFileNoFollow(path string, flag int, perm os.FileMode) (*os.File, error) {
	f, _, err := openNoFollow(path, flag, perm, "write")
	return f, err
}

// OpenFileNoFollowRead opens path read-only under the same guard, so the read
// side of the pipeline is protected too: a FIFO planted at timeline.jsonl,
// interactions.jsonl, transcript.jsonl, findings.jsonl, or manifest.json in an
// exchanged session is refused immediately rather than blocking ReadJSONL or
// LoadManifest in open(2) for ever, and a symlink is refused rather than
// followed out of the session directory. The caller owns the returned file and
// must Close it.
func OpenFileNoFollowRead(path string) (*os.File, error) {
	f, _, err := OpenFileNoFollowReadSize(path)
	return f, err
}

// OpenFileNoFollowReadSize also returns the size checked on the open
// descriptor. Keep a read limit for files that grow after this check.
func OpenFileNoFollowReadSize(path string) (*os.File, int64, error) {
	f, info, err := openNoFollow(path, os.O_RDONLY, 0, "read")
	if err != nil {
		return nil, 0, err
	}
	return f, max(0, info.Size()), nil
}

// ErrFileTooLarge means ReadFileNoFollow refused a file over the given limit.
var ErrFileTooLarge = errors.New("file exceeds read limit")

// ReadFileNoFollow reads at most limit bytes from a regular file. One extra
// byte suffices to detect a file that grows after the size check.
func ReadFileNoFollow(path string, limit int) ([]byte, error) {
	f, size, err := OpenFileNoFollowReadSize(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if size > int64(limit) {
		return nil, ErrFileTooLarge
	}
	data := make([]byte, 0, int(size)+1)
	for {
		data = slices.Grow(data, 1)
		space := data[len(data):cap(data)]
		// Add the probe byte only when the remaining limit is smaller
		// than the available space. The limit itself can be MaxInt.
		if remaining := limit - len(data); remaining < len(space) {
			space = space[:remaining+1]
		}
		n, err := f.Read(space)
		data = data[:len(data)+n]
		if len(data) > limit {
			return nil, ErrFileTooLarge
		}
		if err == io.EOF {
			return data, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

// WriteFileNoFollow is os.WriteFile that refuses to follow a symlink at path
// (see OpenFileNoFollow). It truncates an existing regular file, as os.WriteFile
// does.
func WriteFileNoFollow(path string, data []byte, perm os.FileMode) error {
	f, err := OpenFileNoFollow(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, perm)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// WriteFileAtomicNoFollow replaces path with data all-or-nothing: the bytes
// are written to a same-directory temp file and renamed into place, so a
// failure at any point leaves whatever was at path untouched. WriteFileNoFollow
// cannot promise that — its O_TRUNC open destroys the prior bytes before the
// first write, so a write that then fails leaves a truncated file AND an error,
// which for the offset sidecar meant the one durable record of an external
// audio's clock offset was gone with nothing to roll back to. The no-follow
// guarantee is kept by refusing up front when path names a symlink (rename
// would otherwise replace the planted link rather than follow it, but refusal
// matches WriteFileNoFollow so a hostile session directory cannot even retarget
// the name); the temp file is created fresh in the same directory, so the
// rename never crosses a filesystem.
//
// New files respect the umask. An existing regular file must be writable
// and retains its permissions across the replacement.
func WriteFileAtomicNoFollow(path string, data []byte, perm os.FileMode) error {
	return writeAtomic(path, perm, func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	})
}

// WriteStringAtomicNoFollow applies the same checks as WriteFileAtomicNoFollow
// to rendered documents without copying them into a byte slice.
func WriteStringAtomicNoFollow(path, data string, perm os.FileMode) error {
	return writeAtomic(path, perm, func(w io.Writer) error {
		_, err := io.WriteString(w, data)
		return err
	})
}

// ErrSessionBusy distinguishes overlapping work from malformed input.
var ErrSessionBusy = errors.New("session is busy: wait for the current command to finish and try again")

// LockPipeline coordinates changes to session files and report snapshots.
// The stable directory survives file replacement. Close it to unlock.
func LockPipeline(dir string) (*os.File, error) {
	f, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, ErrSessionBusy
		}
		return nil, fmt.Errorf("lock session: %w", err)
	}
	return f, nil
}

// OutputInfo checks permissions without writing, so status can use it too.
// A replacement needs room for a temporary file in the same directory,
// even when the destination already exists and is writable.
func OutputInfo(path string) (os.FileInfo, error) {
	const write, search = 2, 1 // POSIX access modes
	dir := filepath.Dir(path)
	parent, err := os.Stat(dir)
	if err != nil {
		return nil, err
	}
	if parent.Mode().Perm()&0o222 == 0 {
		return nil, fmt.Errorf("refusing to write %s: its folder is read-only", path)
	}
	if err := syscall.Access(dir, write|search); err != nil {
		return nil, fmt.Errorf("cannot stage %s in its folder: %w", path, err)
	}
	fi, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("refusing to write %s: it is a symlink", path)
	}
	if !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("refusing to write %s: it is not a regular file", path)
	}
	if fi.Mode().Perm()&0o222 == 0 {
		return nil, fmt.Errorf("refusing to write %s: it is read-only", path)
	}
	if err := syscall.Access(path, write); err != nil {
		return nil, fmt.Errorf("cannot write %s: %w", path, err)
	}
	return fi, nil
}

// CheckOutput checks replacement access without truncating the file.
// A missing destination returns nil. The writer repeats this check.
func CheckOutput(path string) (os.FileInfo, error) {
	fi, err := OutputInfo(path)
	if err != nil || fi == nil {
		return fi, err
	}
	f, err := OpenFileNoFollow(path, os.O_WRONLY, 0)
	if err != nil {
		return nil, err
	}
	return fi, f.Close()
}

// writeAtomic stages a stream beside its destination so a failed encode,
// write or close cannot expose a partial replacement to another reader.
func writeAtomic(path string, perm os.FileMode, write func(io.Writer) error) error {
	prior, err := CheckOutput(path)
	if err != nil {
		return err
	}
	if prior != nil {
		perm = 0o600
	}
	dir := filepath.Dir(path)
	var f *os.File
	var tmp string
	for i := 0; ; i++ {
		var rnd [4]byte
		if _, err := rand.Read(rnd[:]); err != nil {
			return err
		}
		// A valid destination can already be at the filename length limit.
		tmp = filepath.Join(dir, fmt.Sprintf(".testimony.tmp-%x", rnd))
		var err error
		f, err = os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, perm)
		if err == nil {
			break
		}
		if !errors.Is(err, fs.ErrExist) || i >= 100 {
			return err
		}
	}
	defer os.Remove(tmp)
	if err := write(f); err != nil {
		f.Close()
		return err
	}
	if prior != nil {
		if err := f.Chmod(prior.Mode().Perm()); err != nil {
			f.Close()
			return err
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// SafeText neutralises untrusted text before it is written into a human-facing
// artefact (report.md) or a terminal line (review). It strips C0/C1 control
// bytes — including the newline and carriage return that could forge report
// structure or split a JSONL record, and the ESC (0x1b) that drives ANSI
// terminal sequences — turns tabs into spaces, and removes every Unicode
// format character (category Cf) along with the line and paragraph
// separators. Cf covers the complete Bidi_Control set behind Trojan-Source
// spoofing (CVE-2021-42574) — so a right-to-left override or an Arabic letter
// mark cannot make a displayed quote or anchor differ from the bytes a verdict
// is recorded against — and equally the invisible characters outside it (ZWSP
// U+200B, word joiner U+2060, ZWNBSP/BOM U+FEFF, soft hyphen U+00AD, the
// U+E00xx tag block) that render as nothing in a terminal or Markdown viewer
// while surviving in the bytes: enumerating the bidi set alone left those as an
// ASCII-smuggling residue, hiding text (for instance an instruction to the
// analysis agent) inside a request or quote the operator reads as clean.
// Attacker-authored transcript, interaction, manifest, and finding text
// therefore cannot inject headings, terminal control sequences, extra lines,
// reordered glyphs, or invisibly-smuggled text. Ordinary text is unchanged.
func SafeText(s string) string {
	return safeText(s, false)
}

func safeText(s string, keepLines bool) string {
	// Ordinary ASCII needs neither a rune mapping nor a Unicode table lookup.
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= ' ' && c < 0x7f) || (keepLines && c == '\n') {
			continue
		}
		return strings.Map(func(r rune) rune {
			if keepLines && r == '\n' {
				return r
			}
			return safeRune(r)
		}, s)
	}
	return s
}

func safeRune(r rune) rune {
	switch {
	case r == '\t':
		return ' '
	case r < 0x20, r >= 0x7f && r <= 0x9f:
		return -1
	case r >= 0xa0 && (unicode.Is(unicode.Cf, r) || r == 0x2028 || r == 0x2029):
		// Format controls (including bidi) and line/paragraph separators.
		return -1
	default:
		return r
	}
}

// ShellPath formats a session directory as a single POSIX shell argument.
// Keep ordinary paths readable. A path that cannot be printed faithfully
// needs manual substitution, never a command for a different directory.
func ShellPath(path string) string {
	if path == "" || SafeText(path) != path {
		return "SESSION_DIR"
	}
	// Quoting protects shell syntax, but a leading dash still looks like
	// an option to commands that receive the resulting argument.
	if strings.HasPrefix(path, "-") {
		path = "./" + path
	}
	for _, r := range path {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' ||
			strings.ContainsRune("/._-", r)) {
			return "'" + strings.ReplaceAll(path, "'", `'\''`) + "'"
		}
	}
	return path
}

// TimelineReadError suggests a merge only when the timeline is missing.
// A damaged or unreadable timeline needs its own diagnostic instead.
func TimelineReadError(dir string, err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("read timeline (run `testimony merge -session %s` first): %w", ShellPath(dir), err)
	}
	return fmt.Errorf("read timeline: %w", err)
}

// RequestSessionName keeps a generated session ID copyable from raw Markdown.
// Its underscore is inside a word. Other manifest values use full inline escaping.
func RequestSessionName(name string) string {
	if _, err := time.Parse(dirLayout, name); err == nil {
		return name
	}
	if display := SafeInline(name); strings.TrimSpace(display) != "" {
		return display
	}
	return "(none)"
}

// SafeInline renders untrusted text inert for a Markdown INLINE context:
// SafeText first (control/format/bidi bytes, and the newlines that could forge
// block structure), then a backslash before each inline-Markdown trigger
// SafeText deliberately passes through. Without the second step a manifest or
// finding value of `![x](http://host/beacon.png)` renders a live remote image —
// a tracking/exfil beacon fired the instant the artefact is opened in a
// Markdown viewer — and `[label](http://host)` an active link disguised as
// evidence. Backslash-escaping renders the triggers as literal text in a viewer
// and keeps them readable in source; ordinary text carries none of these bytes
// and is byte-for-byte unchanged. This is the one home for the escape set, so
// every Markdown artefact built from untrusted text (report.md, the emitted
// analysis request) neutralises the same constructs the same way.
func SafeInline(s string) string {
	s = SafeText(s)
	var b strings.Builder
	start := 0
	// All Markdown triggers are single bytes. Copy runs between them only
	// once the first escape is needed.
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\', '`', '*', '_', '[', ']', '(', ')', '!', '<', '>', '~':
		default:
			continue
		}
		if start == 0 {
			b.Grow(len(s) + 1)
		}
		b.WriteString(s[start:i])
		b.WriteByte('\\')
		b.WriteByte(s[i])
		start = i + 1
	}
	if start == 0 {
		return s
	}
	b.WriteString(s[start:])
	return b.String()
}

// CodeRendersEmpty reports whether s would carry no meaningful content once
// rendered inside a Markdown code span: it reduces to nothing but whitespace
// after SafeText and backtick removal (invisible-only Unicode, backticks alone,
// or literal whitespace — a lone tab, which SafeText maps to a space).
//
// Backticks are part of the predicate because they are part of the rendering: a
// code span strips them (they would otherwise close the span early and let the
// tail render as active markup), so a value made only of backticks renders as
// nothing at all.
//
// This is the one home for that judgement, shared by every surface that decides
// whether such a value is present. A caller deciding whether to show a code span
// at all, rather than fall back to something more informative, must judge
// presence on this rendered form — judging it on s's raw emptiness lets a value
// that renders as nothing through as if it were real content. Just as
// importantly, a surface that ACCEPTS such a value (analyze.NewProvenance
// vetting -model) and a surface that RENDERS it (report's provenance line) must
// agree: with two predicates, a model of backticks alone was accepted at the
// flag, echoed on the success line, and then rendered as "not recorded" in the
// report — the tool contradicting itself about what it had just stored.
func CodeRendersEmpty(s string) bool {
	return rendersEmpty(s, true)
}

// TextRendersEmpty checks for visible plain text without allocating
// a sanitized copy. Backticks count as visible outside code spans.
func TextRendersEmpty(s string) bool {
	return rendersEmpty(s, false)
}

func rendersEmpty(s string, code bool) bool {
	for _, r := range s {
		if r = safeRune(r); r >= 0 && (!code || r != '`') && !unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

// SafeTextLines applies SafeText to s one line at a time, preserving the
// newlines SafeText itself would strip (they fall under r < 0x20). A
// subprocess's captured output — ffmpeg's multi-line metadata dump, a device
// listing — is diagnostic text an operator reads across several lines;
// collapsing it to one line to close the same bidi/invisible-Cf smuggling
// gap SafeText closes elsewhere would cost more readability than the gap is
// worth. Splitting on "\n" first still leaves each line individually safe:
// SafeText strips \r within a line, so no line can reintroduce a carriage
// return to overwrite what precedes it.
func SafeTextLines(s string) string {
	return safeText(s, true)
}

// MaxJSONLLine is the largest single JSONL record the readers accept. It is the
// shared read-side invariant every writer must respect: a record persisted above
// this size is durably unreadable, breaking merge, report, or analyze for the
// whole session, so the capture endpoints reject anything larger rather than
// accept a line no reader can take back.
const MaxJSONLLine = 4 << 20 // 4 MiB

// MaxJSONLBytes caps a JSONL reader's total read across every line in a file,
// the counterpart to MaxJSONLLine bounding a single one. A per-line cap alone
// leaves total file size unbounded: a session's JSONL artefacts are
// attacker-controllable when exchanged (see ReadJSONL's no-follow comment),
// and a file built from many small, well-formed lines defeats MaxJSONLLine
// while still driving json.Unmarshal's per-line allocation into hundreds of
// megabytes for a file only tens of megabytes on disk. Both ReadJSONL and
// analyze.ParseRecords (findings.jsonl's own scanner) enforce it. 16 MiB
// matches the cap analyze.Ingest already applies to untrusted input at the
// same scale; a genuine session's timeline, interactions, transcript, or
// findings file is a small fraction of that. events.rrweb.jsonl is archival
// only — no command reads it back through either scanner, so this cap does
// not bound it.
const MaxJSONLBytes = 16 << 20 // 16 MiB

// Report the affected limit separately from the diagnostic, which includes
// the local filename and must not be sent to the browser.
var (
	ErrJSONLLineLimit = errors.New("JSONL line limit")
	ErrJSONLFileLimit = errors.New("JSONL file limit")
)

// MaxAnswerBytes caps the untrusted model answer read at a validation boundary
// (analyze.Ingest, drafttests.Ingest), mirroring the bounded reads elsewhere
// (the demo server's 8 MiB body cap, the 4 MiB JSONL line cap). An answer is
// read from stdin or a file and is the one input the tool never trusts, so a
// multi-gigabyte one must not OOM the process before validation runs. It is
// generous for a genuine multi-record answer; anything larger is rejected, not
// buffered. It sits beside the JSONL caps because it bounds input at the same
// scale and for the same reason.
const MaxAnswerBytes = 16 << 20 // 16 MiB

// jsonlEncoder returns a json.Encoder configured exactly as WriteJSONL's own
// encoders are, so a size measured against it predicts what WriteJSONL will
// later check and write. HTML escaping is disabled: JSONL artefacts are never
// embedded in HTML, and escaping turns a literal <, >, or & into a six-byte
// \uXXXX sequence — inflation the capture-side JSON compaction
// never applies, so a record sized against an escaping encoder could pass a
// capture-time guard and still be rejected once WriteJSONL re-encodes it.
func jsonlEncoder(w io.Writer) *json.Encoder {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc
}

// jsonlLine counts the encoder's bytes without keeping another copy. A nil
// destination measures only. When writing, stop forwarding bytes as soon as
// the current budget is exceeded, but count the entire line for diagnostics.
// The staged file is discarded on any overrun.
type jsonlLine struct {
	dst         io.Writer
	size, limit int
}

func (line *jsonlLine) Write(p []byte) (int, error) {
	line.size += len(p)
	if line.dst == nil || line.size > line.limit {
		return len(p), nil
	}
	return line.dst.Write(p)
}

// EncodedLen returns the byte length WriteJSONL would give v as one JSONL
// line, including its terminating newline. It exists so a capture-time guard
// can check a value it is about to hand to a later WriteJSONL call — such as
// the timeline entry a captured interaction or utterance will become at merge
// — against the same measurement WriteJSONL makes,
// rather than against the differently-shaped record it received.
func EncodedLen[T any](v T) (int, error) {
	var line jsonlLine
	// Match WriteJSONL's addressable row, including any field that
	// implements MarshalJSON or MarshalText only on its pointer type.
	if err := jsonlEncoder(&line).Encode(&v); err != nil {
		return 0, err
	}
	return line.size, nil
}

// NewJSONLSizer returns an EncodedLen equivalent for a sequence of rows.
// Reuse the encoder, counting writer and addressable value within one pass.
func NewJSONLSizer[T any]() func(T) (int, error) {
	var line jsonlLine
	var row T
	enc := jsonlEncoder(&line)
	return func(v T) (int, error) {
		row = v
		line.size = 0
		if err := enc.Encode(&row); err != nil {
			return 0, err
		}
		return line.size, nil
	}
}

// NewLineScanner applies the raw file and line limits used by session
// readers, including the cast importer. ScanLines removes CRLF and can
// return an unterminated last line. Count the actual bytes consumed in
// both cases, with one lookahead byte to distinguish EOF at the limit.
// A zero file limit is for streaming re-ingest guards only.
func NewLineScanner(r io.Reader, lineLimit, fileLimit int) *bufio.Scanner {
	return newLineScanner(r, lineLimit, fileLimit, 64<<10)
}

func newLineScanner(r io.Reader, lineLimit, fileLimit, initial int) *bufio.Scanner {
	if fileLimit > 0 {
		r = io.LimitReader(r, int64(fileLimit)+1)
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, min(initial, lineLimit+1)), lineLimit+1)
	var total, lines int
	sc.Split(func(data []byte, atEOF bool) (int, []byte, error) {
		n, token, err := bufio.ScanLines(data, atEOF)
		if n > lineLimit {
			return 0, nil, bufio.ErrTooLong
		}
		if fileLimit > 0 && n > 0 {
			lines++
			total += n
			if total > fileLimit {
				return 0, nil, fmt.Errorf("%w: exceeds %d bytes across %d lines; refusing to read", ErrJSONLFileLimit, fileLimit, lines)
			}
		}
		return n, token, err
	})
	return sc
}

// ReadJSONL decodes a JSON-Lines file into a slice of T. Blank lines are
// skipped. A missing file is an error; an empty file yields an empty slice.
func ReadJSONL[T any](path string) ([]T, error) {
	return readJSONL[T](context.Background(), path, false, nil)
}

// ReadPlainJSONL reads plain records with no JSON or text unmarshal
// methods, including on nested fields. A malformed row may be decoded
// twice to preserve the diagnostic. For other types use ReadJSONL.
func ReadPlainJSONL[T any](path string) ([]T, error) {
	return readJSONL[T](context.Background(), path, true, nil)
}

// ScanPlainJSONL reads an open source once, reusing a row for each nonblank
// line. The callback gets the one-based record number and resets the row
// for the next decode. The caller closes the source.
func ScanPlainJSONL[T any](ctx context.Context, source *RecordSource, visit func(*T, int)) error {
	_, err := decodeJSONL(ctx, source.File, source.before.Size(), true, func(row *T, n int, _, _ int64) { visit(row, n) })
	return err
}

// MapPlainJSONL converts each decoded row as it arrives. Use this when
// retaining the input slice as well as its converted form would duplicate
// an entire file in memory. Like ScanPlainJSONL, the callback receives a
// one-based ordinal and resets the row for the next decode.
func MapPlainJSONL[T, U any](path string, convert func(*T, int) U) ([]U, error) {
	return MapPlainJSONLContext(context.Background(), path, convert)
}

// MapPlainJSONLContext stops between rows when a client leaves. No partial
// slice escapes to callers on cancellation, even with a buffered next row.
func MapPlainJSONLContext[T, U any](ctx context.Context, path string, convert func(*T, int) U) ([]U, error) {
	var out []U
	_, err := readJSONL(ctx, path, true, func(row *T, n int, size, sampled int64) {
		out = appendRow(out, convert(row, n), size, sampled)
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func appendRow[T any](out []T, row T, size, sampled int64) []T {
	// Use the running average only when growth is necessary. Bound
	// each growth step so a few large pastes after many short events
	// cannot inflate the estimate for the entire file. Cap the extra
	// slots, not the total, or large streams revert to repeated copying.
	if len(out) == cap(out) && len(out) >= 512 {
		estimate := min(size*int64(len(out)+1)/sampled, int64(len(out))*4, int64(len(out))+(64<<10))
		if estimate > int64(cap(out)) {
			out = slices.Grow(out, int(estimate)-len(out))
		}
	}
	return append(out, row)
}

func readJSONL[T any](ctx context.Context, path string, plain bool, visit func(*T, int, int64, int64)) ([]T, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Open through the no-follow guard rather than os.Open: a session's JSONL
	// artefacts are attacker-controllable when the session was exchanged, and a
	// FIFO planted at one would block os.Open in open(2) for ever waiting for a
	// writer, hanging merge, report, or analyze on a session merely received.
	f, size, err := OpenFileNoFollowReadSize(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return decodeJSONL(ctx, f, size, plain, visit)
}

func decodeJSONL[T any](ctx context.Context, f *os.File, size int64, plain bool, visit func(*T, int, int64, int64)) ([]T, error) {
	path := f.Name()
	var out []T
	var dst *T
	if visit != nil {
		dst = new(T)
	}
	size = min(max(0, size), MaxJSONLBytes)
	sc := newLineScanner(f, MaxJSONLLine, MaxJSONLBytes, int(min(size+1, 64<<10)))
	var sampled int64
	var input *bytes.Reader
	var decoder *json.Decoder
	line, ordinal := 0, 0
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !sc.Scan() {
			break
		}
		line++
		raw := sc.Bytes()
		sampled += int64(len(raw)) + 1
		// Skip blank lines, including whitespace-only ones (as may appear in a
		// hand-edited or exchanged session), matching analyze.Load so the two
		// JSONL readers agree on what counts as blank.
		if len(bytes.TrimSpace(raw)) == 0 {
			continue
		}
		ordinal++
		var zero T
		if visit == nil {
			out = appendRow(out, zero, size, sampled)
			dst = &out[len(out)-1]
		}
		// Reuse a decoder only for runs of short rows. Keep large
		// records in the scanner buffer to avoid holding a second copy.
		decoded := false
		if reuseShortRowDecoder && plain && ordinal > 16 && len(raw) <= 512 {
			if decoder == nil {
				input = new(bytes.Reader)
				decoder = json.NewDecoder(input)
			}
			// Keep leading space for offsets, but leave no trailing
			// whitespace buffered for the next row. A successful Decode
			// alone does not rule out a second value on the same line.
			trimmed := bytes.TrimRight(raw, " \t\r\n")
			input.Reset(trimmed)
			start := decoder.InputOffset()
			decoded = decoder.Decode(dst) == nil && decoder.InputOffset()-start == int64(len(trimmed))
			if !decoded {
				*dst = zero
				decoder = nil
			}
		}
		if !decoded {
			if err := json.Unmarshal(raw, dst); err != nil {
				return nil, fmt.Errorf("%s:%d: %w", path, line, err)
			}
		}
		if visit != nil {
			visit(dst, ordinal, size, sampled)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return out, nil
}

// Batch writes to a staged file without reserving a large buffer for
// ordinary short transcripts or small review queues.
func recordBuffer(dst io.Writer, rows int) *bufio.Writer {
	if rows >= 512 {
		return bufio.NewWriterSize(dst, 64<<10)
	}
	return bufio.NewWriter(dst)
}

// WriteJSONL writes each value as one JSON line to path. It refuses to follow a
// symlink at path (see OpenFileNoFollow) so writing a session artefact — even
// from an untrusted, downloaded session directory — cannot be redirected to an
// arbitrary file outside the session.
//
// The transcript and timeline must fit the limits ReadJSONL enforces.
// Encode each record once, measuring its newline as part of the line. Only
// publish the staged file after every record fits and the final flush succeeds.
// Files with human decisions instead use CommitRecords and AppendRecord under
// their shared lock.
func WriteJSONL[T any](path string, values []T) error {
	i := 0
	return WriteJSONLRows(path, len(values), func() *T {
		row := &values[i]
		i++
		return row
	})
}

// WriteJSONLRows writes exactly count rows with the same checks and atomic
// publication as WriteJSONL. The producer can reuse the row on the next call.
func WriteJSONLRows[T any](path string, count int, next func() *T) error {
	return writeAtomic(path, 0o644, func(dst io.Writer) error {
		w := recordBuffer(dst, count)
		line := jsonlLine{dst: w}
		enc := jsonlEncoder(&line)
		var total int
		for i := range count {
			line.size = 0
			line.limit = min(MaxJSONLLine, MaxJSONLBytes-total)
			if err := enc.Encode(next()); err != nil {
				return err
			}
			if line.size > MaxJSONLLine {
				return fmt.Errorf("%s: line %d of the output encodes to %d bytes, over the %d-byte %w", path, i+1, line.size, MaxJSONLLine, ErrJSONLLineLimit)
			}
			total += line.size
			if total > MaxJSONLBytes {
				return fmt.Errorf("%s: output would be %d bytes across %d lines, over the %d-byte %w ReadJSONL enforces; refusing to write a session no command could read back", path, total, i+1, MaxJSONLBytes, ErrJSONLFileLimit)
			}
		}
		return w.Flush()
	})
}
