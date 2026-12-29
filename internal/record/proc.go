package record

import (
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/tail"
)

// proc is the minimal process surface the lifecycle drives, so the SIGINT →
// wait → SIGKILL state machine is testable over a fake without spawning ffmpeg.
type proc interface {
	Start() error
	Signal(os.Signal) error
	Wait() error
	// DiedOf reports whether the process was terminated by sig, as opposed to
	// exiting on its own (cleanly or otherwise). Valid only after Wait has
	// returned; the answer is what lets waitForStop tell a recorder its SIGKILL
	// actually cut short from one that had already finalised at the boundary.
	DiedOf(sig syscall.Signal) bool
}

// execProc adapts an *exec.Cmd to proc. Each recorder runs in its own process
// group (Setpgid) so the terminal's Ctrl+C does not reach ffmpeg directly —
// record signals each child itself, giving a controlled shutdown.
type execProc struct {
	cmd *exec.Cmd
}

func (e *execProc) Start() error { return e.cmd.Start() }

func (e *execProc) Signal(sig os.Signal) error {
	if e.cmd.Process == nil {
		return nil
	}
	return e.cmd.Process.Signal(sig)
}

func (e *execProc) Wait() error { return e.cmd.Wait() }

// DiedOf reads the reaped state cmd.Wait recorded. Callers hold the
// happens-before edge (they read only after the reaper's close(done), which
// follows Wait), so ProcessState is stable here.
func (e *execProc) DiedOf(sig syscall.Signal) bool {
	ps := e.cmd.ProcessState
	if ps == nil {
		return false
	}
	ws, ok := ps.Sys().(syscall.WaitStatus)
	return ok && ws.Signaled() && ws.Signal() == sig
}

// stderrRetain caps how much of a child's stderr lockedBuffer keeps. A record
// session is long-running by design, and avfoundation floods stderr when a device
// stalls ("frame dropped", mux-queue warnings), so an unbounded buffer could grow by
// hundreds of MB over a session and OOM the parent — which, because each recorder is
// in its own process group with the parent as the only signaller, would orphan the
// ffmpeg children still recording. Only the trailing bytes are ever read (tail() uses
// ≤1200), so retaining a bounded window loses nothing diagnostic while bounding memory.
const stderrRetain = tail.Limit

// lockedBuffer is a concurrency-safe, memory-bounded sink for a child's stderr:
// os/exec copies stderr on its own goroutine while the lifecycle reads the tail from
// another. It keeps only the trailing stderrRetain bytes.
type lockedBuffer struct {
	mu  sync.Mutex
	buf tail.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.Write(p)
}

// tail returns the trailing portion of the captured stderr for error messages,
// prefixing an ellipsis whenever earlier bytes were dropped (by the retention cap or
// the tail bound), so a truncation is visible rather than silent.
func (l *lockedBuffer) tail() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	const max = 1200
	b := l.buf.Bytes()
	if len(b) > max {
		// Advance the cut to the next rune boundary so the tail never opens
		// mid-rune: a split UTF-8 sequence (a non-ASCII device name in ffmpeg's
		// listing straddling the cut) renders as replacement garbage.
		i := len(b) - max
		for i < len(b) && !utf8.RuneStart(b[i]) {
			i++
		}
		return "…" + session.SafeTextLines(string(b[i:]))
	}
	if l.buf.Dropped() {
		return "…" + session.SafeTextLines(string(b))
	}
	return session.SafeTextLines(string(b))
}

// liveChild is one running recorder plus the machinery to reap it exactly once.
type liveChild struct {
	stream  string
	p       proc
	stderr  *lockedBuffer
	elapsed time.Duration // time until Wait returned; read only after done is closed
	done    chan struct{} // closed once, when Wait returns
	err     error         // Wait result; read only after done is closed
	killed  bool          // set by waitForStop when its escalation SIGKILL terminated the child, or when the child could not be reaped at all; read after stopAll
}

// watch starts the single reaper goroutine. It must be called exactly once,
// after p.Start() succeeds.
func (c *liveChild) watch() {
	started := time.Now()
	go func() {
		c.err = c.p.Wait()
		c.elapsed = time.Since(started)
		close(c.done)
	}()
}

// newLiveChild wraps an already-started proc and begins watching it.
func newLiveChild(stream string, p proc, stderr *lockedBuffer) *liveChild {
	c := &liveChild{stream: stream, p: p, stderr: stderr, done: make(chan struct{})}
	c.watch()
	return c
}

// waitForStop gives ffmpeg time to write the trailer after SIGINT. Escalate
// only on timeout and bound the final wait even if the recorder is wedged.
func waitForStop(c *liveChild, grace time.Duration) {
	select {
	case <-c.done:
		return
	case <-time.After(grace):
	}
	// The recorder did not finalise its container within the grace period. SIGKILL
	// leaves whatever bytes were flushed — for an MP4, whose moov atom is written
	// only on clean shutdown, that is very likely a truncated, unplayable file. Mark
	// it so finaliseOutputs surfaces the risk instead of blessing the file by size.
	// Each child has one stop goroutine. stopAll joins them before reading killed.
	_ = c.p.Signal(syscall.SIGKILL)
	select {
	case <-c.done:
		// Condemn the artefact only when the SIGKILL is what actually terminated the
		// recorder. A child that finalised and exited cleanly right at the grace
		// boundary can still land here — the reaper closes done only after Wait
		// returns (which also joins the stderr copier), so there is a scheduling
		// window between a clean exit and done becoming readable, and select picks
		// randomly when both cases are ready. In that window the SIGKILL hits an
		// already-exited process (a no-op); marking such a child killed reported a
		// complete, playable recording as "likely truncated or unplayable" and failed
		// the run. The reaped wait status is ground truth for who ended the process,
		// and c.err/ProcessState are stable once done is closed.
		c.killed = c.p.DiedOf(syscall.SIGKILL)
	case <-time.After(stopReapGrace):
		// Even SIGKILL did not produce an exit within the reap grace: the child is
		// pinned in an uninterruptible kernel wait (a wedged capture driver defers
		// signal delivery until the kernel call returns — possibly never), so no wait
		// can reap it. Without this bound the whole shutdown hangs on the unbounded
		// receive and never reach finaliseOutputs or the next-command block. Abandon the reaper
		// goroutine (it closes done if the child ever dies; nothing else can reap it —
		// the same accepted leak as probeDevices' probeKillGrace path) and treat the
		// artefact as untrusted so finaliseOutputs surfaces it. This mirrors the bound
		// d9098a7 gave probeDevices, whose comment established that this very wait can
		// never complete for a wedged child.
		c.killed = true
	}
}
