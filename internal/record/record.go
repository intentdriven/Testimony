// Package record implements `testimony record`: a managed capture launcher.
// One command creates the session directory, writes manifest.json with the
// shared t0_epoch_ms anchor (via session.Create, the same code path demo uses),
// starts the microphone recorder — and, with -video, the screen recorder — as
// ffmpeg subprocesses, prints status, and runs until Ctrl+C. On SIGINT/SIGTERM/SIGHUP
// it stops each recorder cleanly (SIGINT so ffmpeg finalises its container,
// SIGKILL only on timeout), shuts any demo server down, and prints the exact
// downstream commands with the real session path. Audio-only is the default;
// screen video is opt-in retained evidence, not yet consumed downstream.
//
// Everything device-facing is isolated behind pure builders (micArgs,
// screenArgs, parseAVDevices, plan, classifyRecorderExit) and a small proc
// interface, so the argv, flag, manifest, lifecycle, TCC-classifier, and
// platform-plan logic is unit-tested without ffmpeg or a TTY; only the actual
// spawning and the live demo run need the real tools and are skipped in CI.
package record

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/intentdriven/Testimony/internal/demo"
	"github.com/intentdriven/Testimony/internal/session"
)

// stopGrace is how long each recorder is given to finalise its container after
// SIGINT before it is escalated to SIGKILL.
//
// stopGrace and startupWindow are vars rather than consts only so the lifecycle
// tests can shrink them: exercising the interaction between the stop path and
// the start-up classification otherwise costs five seconds of wall clock per
// assertion. Production never reassigns them.
var stopGrace = 5 * time.Second

// stopReapGrace bounds how long waitForStop waits for the reaper after the
// escalation SIGKILL, mirroring recorders.go's probeKillGrace. A wedged capture
// driver can defer even SIGKILL delivery indefinitely (the child is pinned in an
// uninterruptible kernel wait), so an unbounded reap here would hang the whole
// shutdown on one bad recorder. A var only so tests can shrink it.
var stopReapGrace = 2 * time.Second

// startupWindow bounds how soon after a recorder starts an exit is still
// treated as a start-up failure (e.g. a TCC denial, which fails within a
// second or two). A recorder that ran longer than this before exiting cannot
// be a start-up denial, so it is reported as an unexpected mid-session stop
// rather than mislabelled as a permissions problem.
var startupWindow = 5 * time.Second

// Test seams: overridden in tests to drive the lifecycle without installing a
// real signal handler, spawning ffmpeg, or binding a port for the demo server.
// In production they are the real implementations.
var (
	notifyContext    = defaultNotifyContext
	startRecordersFn func(string, []string, io.Writer) ([]*liveChild, error) // nil uses the real devices
	bindDemoFn       = demo.Bind
	serveDemoFn      = demo.ServeListener
	shutdownDemoFn   = demo.Shutdown
)

// defaultNotifyContext returns a context cancelled on SIGINT/SIGTERM/SIGHUP —
// SIGHUP because closing the terminal window mid-session is an observed way
// real sessions end, and it must finalise exactly like Ctrl+C. It is the
// production notifyContext.
func defaultNotifyContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
}

// Options configures one record run. Flag parsing lives in the CLI; Run takes
// the resolved values.
type Options struct {
	Command     string    // shell command for the next steps, defaults to testimony
	Out         string    // root directory for new session folders
	App         string    // application under test
	Participant string    // participant pseudonym
	Tasks       []string  // tasks the participant will attempt
	Commit      string    // build/commit hash under test (optional)
	Video       bool      // also capture the screen to screen.mp4
	Demo        bool      // also serve the instrumented demo app into the session
	Addr        string    // demo server listen address (with -demo)
	GOOS        string    // runtime.GOOS override for tests; empty means real
	Log         io.Writer // status sink; defaults to os.Stderr
}

// Keep the first failed status write across a multi-line update. A closed
// output pipe must stop capture even when the final line would succeed.
type captureLog struct {
	out io.Writer
	err error
}

func (l *captureLog) Write(p []byte) (int, error) {
	if l.err != nil {
		return 0, l.err
	}
	n, err := l.out.Write(p)
	if err == nil && n != len(p) {
		err = io.ErrShortWrite
	}
	l.err = err
	return n, err
}

// Keep recorder diagnoses in the returned error if the log cannot show them.
func (l *captureLog) problem(msg string) {
	if _, err := fmt.Fprintf(l, "\n%s\n", msg); err != nil {
		l.err = errors.Join(err, errors.New(msg))
	}
}

func (l *captureLog) failure(dir string) error {
	if l.err == nil {
		return nil
	}
	return fmt.Errorf("write recording status for session %s: %w", session.SafeText(dir), l.err)
}

// Run performs one managed capture session. It blocks until interrupted.
func Run(opts Options) error {
	if opts.Log == nil {
		opts.Log = os.Stderr
	}
	goos := opts.GOOS
	if goos == "" {
		goos = runtime.GOOS
	}

	// -demo seeds the demo app-under-test name and a task when none are given,
	// matching a standalone `testimony demo` session.
	app := opts.App
	tasks := opts.Tasks
	if opts.Demo {
		if app == "" {
			app = demo.DefaultApp
		}
		if len(tasks) == 0 {
			tasks = []string{demo.DefaultTask}
		}
	}
	participant := opts.Participant
	if participant == "" {
		participant = "P1"
	}

	// Bind the demo port, if requested, before the session directory exists or
	// any recorder is spawned. demo.CheckAddr (called by the CLI) only parses
	// -addr; a well-formed address can still fail to bind (the port is taken,
	// or the host cannot be listened on), and binding is the only way to learn
	// that. Binding first, like demo.Run itself does, means a refused bind never
	// leaves a stray session directory (or, on a platform with capture, a
	// recorder already spawned and then stopped) behind.
	var ln net.Listener
	var err error
	if opts.Demo {
		ln, err = bindDemoFn(opts.Addr)
		if err != nil {
			return fmt.Errorf("start demo server: %w", err)
		}
	}

	// Probe before anchoring the clock. Device enumeration can take longer
	// than the report window, and a managed WAV starts at session time zero.
	recorders, skips := plan(goos, opts.Video)
	start := startRecordersFn
	if start == nil {
		devices, err := prepareDevices(opts.Out, recorders)
		if err != nil {
			if ln != nil {
				ln.Close()
			}
			return err
		}
		start = devices.startRecorders
	}

	lock, err := session.Create(opts.Out, time.Now(), session.Manifest{
		App:         app,
		Commit:      opts.Commit,
		Participant: participant,
		Tasks:       tasks,
	})
	if err != nil {
		if ln != nil {
			ln.Close()
		}
		return err
	}
	defer lock.Close()
	dir := lock.Name()
	log := &captureLog{out: opts.Log}
	opts.Log = log
	fmt.Fprintf(opts.Log, "testimony record — session started\n\n  session dir : %s\n", session.SafeText(dir))

	for _, s := range skips {
		fmt.Fprintf(opts.Log, "  skipped     : %s\n", s)
	}

	// Install the interrupt handler BEFORE spawning any recorder or the demo
	// server. Each recorder runs in its own process group (Setpgid), so the
	// terminal's Ctrl+C never reaches ffmpeg directly — stopAll is the only path
	// that signals the children, so it must be reachable from the very first
	// spawn. Installing it after startRecorders left a startup window in which a
	// Ctrl+C killed record under Go's default handler while the already-spawned
	// ffmpeg children were orphaned and kept recording.
	ctx, stop := notifyContext()
	defer stop()

	var children []*liveChild
	if log.err != nil {
		err = fmt.Errorf("write recording status: %w", log.err)
	} else {
		children, err = start(dir, recorders, opts.Log)
	}
	if err != nil {
		if ln != nil {
			ln.Close()
		}
		// A refused start (ffmpeg missing, no usable device, a later stream
		// failing before the first ever wrote output) must not leave a
		// stray, empty session directory behind — the same guarantee
		// session.Create and demo.serveOrCleanup already give on their own
		// failure paths. Only remove it when nothing but the manifest was
		// written: startRecordersFn stops (and finalises) any earlier
		// stream in this run before returning an error, so a real partial
		// capture can already be on disk and must survive.
		if onlyManifest(dir) {
			os.RemoveAll(dir)
		}
		return err
	}
	audioCaptured := contains(recorders, streamMicrophone)
	// capturePossible distinguishes "no audio was captured this run" from "this
	// platform cannot capture audio at all": plan() (platform.go) plans
	// microphone capture only on darwin, and nextCommands must not send an
	// operator on any other platform chasing a microphone permission prompt
	// that does not exist there. Reusing audioCaptured (rather than, say,
	// len(recorders) > 0) keeps this tied to the microphone specifically, so
	// it stays correct even if plan() ever grows a screen-only platform.
	capturePossible := audioCaptured

	var srv *http.Server
	if opts.Demo {
		srv, err = serveDemoFn(ln, opts.Addr, dir)
		if err != nil {
			stopAll(children)
			// Same guarantee as the startRecordersFn failure path above: don't
			// leave a stray, manifest-only session directory behind. Only
			// reachable when serveOn's own stream-file opens fail (disk full,
			// read-only filesystem) right after session.Create succeeded and no
			// recorder has written anything yet.
			if onlyManifest(dir) {
				os.RemoveAll(dir)
			}
			return fmt.Errorf("start demo server: %w", err)
		}
	}

	// Print the address the demo server actually bound (Serve records it on
	// the returned server), not the requested one: with -addr :0 the requested
	// form renders the unopenable http://localhost:0.
	statusAddr := opts.Addr
	if srv != nil && srv.Addr != "" {
		statusAddr = srv.Addr
	}
	running := len(children) > 0 || srv != nil
	printStatus(opts.Log, recorders, opts.Demo, statusAddr, running)

	// Nothing is running to wait on (degraded platform, no demo): the session
	// dir and manifest are written; print next steps and exit cleanly.
	if !running {
		fmt.Fprintf(opts.Log, "\n%s\n", nextCommands(opts.Command, dir, audioCaptured, capturePossible))
		return log.failure(dir)
	}
	if log.err != nil {
		// The operator cannot see how to stop. Take the interrupt path
		// immediately so every recorder gets to finalize its output.
		stop()
	}

	var ctxEarly, ctxAtStartupOf map[*liveChild]bool
	select {
	case <-ctx.Done():
		fmt.Fprintln(opts.Log, "\nstopping — finalising capture files…")
		// A recorder may have exited on its own in the instant before the
		// signal arrived: sample that now, before stopAll's SIGINT reaches the
		// survivors and makes a live recorder's own clean shutdown
		// indistinguishable from a self-exit moments earlier — the same
		// ordering constraint the other case observes below. Without this, an
		// already-dead recorder fell through to finaliseOutputs exactly like a
		// normally-stopped one: misdiagnosed as still blocked on its
		// permission prompt when it produced nothing, or silently accepted as
		// a clean session when it left a partial artefact.
		ctxEarly, ctxAtStartupOf = sampleEarlyExits(children)
	case dead := <-anyExit(children):
		// A recorder exited before we asked it to stop. Within the startup
		// window this is most often a TCC denial; a later exit is an unexpected
		// mid-session stop (e.g. a device disconnect). Stop the rest and report
		// actionably, letting the classifier decide the phrasing.
		//
		// The reaper measures each child's lifetime. Take the set of
		// self-exits before signaling survivors, even when starting a
		// sibling or shutting down the demo delays the diagnosis.
		early, atStartupOf := sampleEarlyExits(children)
		stopAll(children)
		demoErr := stopDemo(srv)
		// An early exit is reported the same way as a recorder that produced
		// nothing (docs/reference/cli.md) — which includes validating what the
		// OTHER recorders left behind and printing the next-command block. A
		// session whose recorder died mid-way still holds whatever was captured
		// up to that point (a partial audio.wav is transcribable), and without
		// this the operator got the classification but no word on whether the
		// artefacts are usable or what to run next.
		//
		// Every early-exited child is excluded from the artefact sweep: each
		// one's story is a classifyRecorderExit call below, and
		// classifyMissingOutput's stayed-blocked-on-the-prompt narrative is
		// disproved by the very exit that brought it here — running both
		// printed mutually exclusive diagnoses (and the stderr tail twice) for
		// the same recorder. Excluding only the single child anyExit's select
		// happened to pick left a second, equally self-exited child routed
		// through classifyMissingOutput regardless — misdiagnosed as still
		// blocked on a permission prompt it had already failed past, with its
		// own exit status never surfaced at all. Their artefacts still count
		// towards the Next block.
		others := make([]*liveChild, 0, len(children))
		for _, c := range children {
			if !early[c] {
				others = append(others, c)
			}
		}
		audioReady, problems := finaliseOutputs(dir, others)
		for c := range early {
			if c.stream == streamMicrophone {
				if fi, err := os.Stat(expectedOutput(dir, c.stream)); err == nil && fi.Size() > 0 {
					audioReady = true
				}
			}
		}
		for _, p := range problems {
			log.problem(p)
		}
		// dead's own diagnosis is the error Run returns below; every other
		// early-exited child gets the same honest diagnosis here instead,
		// since only one classification can be the command's single exit
		// error. Each child has its own elapsed time at exit.
		for _, c := range children {
			if c == dead || !early[c] {
				continue
			}
			log.problem(classifyRecorderExit(c.stream, c.err, c.stderr.tail(), atStartupOf[c]))
		}
		fmt.Fprintf(opts.Log, "\n%s\n", nextCommands(opts.Command, dir, audioReady, capturePossible))
		recorderErr := errors.New(classifyRecorderExit(dead.stream, dead.err, dead.stderr.tail(), atStartupOf[dead]))
		return errors.Join(recorderErr, demoErr, log.failure(dir))
	}

	stopAll(children)
	demoErr := stopDemo(srv)

	// Finalisation validates that each recorder actually left a usable artefact.
	// A recorder blocked on its TCC prompt for the whole session finalises no
	// container on SIGINT — audio.wav (or screen.mp4) is absent or empty — and
	// this is the only place that catches it, since it never exited on its own.
	//
	// A recorder sampled as an early exit above (ctxEarly) is excluded here and
	// diagnosed through classifyRecorderExit instead, the same treatment the
	// anyExit case gives a self-exited recorder: classifyMissingOutput's
	// stayed-blocked-on-the-prompt narrative would be disproved by the very
	// exit that brought it here, and a partial artefact from an early exit
	// would otherwise pass finaliseOutputs's size check and be presented as a
	// clean stop rather than a capture that ended early.
	others := children
	if len(ctxEarly) > 0 {
		others = make([]*liveChild, 0, len(children))
		for _, c := range children {
			if !ctxEarly[c] {
				others = append(others, c)
			}
		}
	}
	audioReady, problems := finaliseOutputs(dir, others)
	for c := range ctxEarly {
		if c.stream == streamMicrophone {
			if fi, err := os.Stat(expectedOutput(dir, c.stream)); err == nil && fi.Size() > 0 {
				audioReady = true
			}
		}
	}
	for _, c := range children {
		if ctxEarly[c] {
			problems = append(problems, classifyRecorderExit(c.stream, c.err, c.stderr.tail(), ctxAtStartupOf[c]))
		}
	}
	for _, p := range problems {
		log.problem(p)
	}
	fmt.Fprintf(opts.Log, "\n%s\n", nextCommands(opts.Command, dir, audioReady, capturePossible))
	if len(problems) > 0 && log.err == nil {
		return errors.Join(errors.New("capture incomplete — see the messages above"), demoErr)
	}
	return errors.Join(demoErr, log.failure(dir))
}

// stopDemo stops the demo capture server, when one is running, through demo's
// bounded shutdown helper. Both of Run's exit paths — the Ctrl+C branch and the
// recorder-exited branch — go through this one function so neither can drift
// back to stopping the server itself: srv.Shutdown with a context that never
// expires blocks for as long as any connection stays open, so a single stalled
// browser tab left `testimony record -demo` hanging on Ctrl+C instead of
// finalising the session. That is the hang demo.Shutdown exists to prevent, and
// it is only prevented where the helper is actually used.
func stopDemo(srv *http.Server) error {
	if srv == nil {
		return nil
	}
	// A stream close can report delayed write failures. Return them after
	// checking the recorders so the operator gets both diagnoses.
	if err := shutdownDemoFn(srv); err != nil {
		return fmt.Errorf("finalize demo capture: %w", err)
	}
	return nil
}

// finaliseOutputs validates each stopped recorder's expected artefact and turns
// any that produced nothing into an actionable explanation. It reports whether a
// usable audio.wav is present, so the Next block can decide whether to offer
// transcribe. An empty events.rrweb.jsonl is deliberately not checked here — the
// browser may legitimately not batch any rrweb events, and interactions.jsonl
// carries the evidence regardless.
func finaliseOutputs(dir string, children []*liveChild) (audioReady bool, problems []string) {
	for _, c := range children {
		out := expectedOutput(dir, c.stream)
		fi, err := os.Stat(out)
		hasData := err == nil && fi.Size() > 0
		if c.killed {
			// The recorder was force-terminated because it did not finalise within the
			// grace period, so even a non-empty file may be truncated/unplayable (an MP4
			// missing its moov atom especially). Surface it rather than let the size
			// check bless a broken artefact. A PCM WAV survives a kill largely intact
			// (only the RIFF sizes go stale), so a present audio.wav is still offered for
			// transcription; a killed screen.mp4 is not consumed downstream regardless.
			problems = append(problems, classifyKilledOutput(c.stream, filepath.Base(out), hasData, c.stderr.tail()))
			if c.stream == streamMicrophone && hasData {
				audioReady = true
			}
			continue
		}
		if hasData {
			if c.stream == streamMicrophone {
				audioReady = true
			}
			continue
		}
		problems = append(problems, classifyMissingOutput(c.stream, filepath.Base(out), c.stderr.tail()))
	}
	return audioReady, problems
}

// expectedOutput is the artefact path a recorder for the given stream writes
// into the session directory. Pure: it is the single source of truth for both
// the ffmpeg output argv and the finalise-time validation.
func expectedOutput(dir, stream string) string {
	if stream == streamScreen {
		return filepath.Join(dir, session.ScreenFile)
	}
	return filepath.Join(dir, session.AudioFile)
}

type captureDevices struct {
	ffmpeg      string
	screenIndex int
	mics        []string
}

func prepareDevices(root string, streams []string) (captureDevices, error) {
	if len(streams) == 0 {
		return captureDevices{}, nil
	}
	// Check the requested destination before spending time on a device
	// probe. Only the timestamped session itself must wait for the probe.
	if _, err := session.PrepareRoot(root); err != nil {
		return captureDevices{}, err
	}
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		return captureDevices{}, fmt.Errorf("ffmpeg not found on PATH (needed for recording). Choose local if offered by the Testimony installer or run brew install ffmpeg with Homebrew")
	}
	screenIndex, mics, err := probeDevices(ffmpeg, contains(streams, streamScreen))
	if err != nil {
		return captureDevices{}, err
	}
	return captureDevices{ffmpeg: ffmpeg, screenIndex: screenIndex, mics: mics}, nil
}

// startRecorders starts one ffmpeg process group per requested stream.
func (d captureDevices) startRecorders(dir string, streams []string, log io.Writer) ([]*liveChild, error) {
	// The microphone is captured via avfoundation ":default" (micArgs), so ffmpeg
	// resolves the system default at capture time. Log the detected input roster
	// so a virtual audio driver shadowing the real mic is visible before a session
	// is recorded to silence.
	if contains(streams, streamMicrophone) && len(d.mics) > 0 {
		if _, err := fmt.Fprint(log, formatAudioRoster(d.mics)); err != nil {
			return nil, fmt.Errorf("write recording status: %w", err)
		}
	}

	var children []*liveChild
	for _, stream := range streams {
		out := expectedOutput(dir, stream)
		if _, err := session.CheckOutput(out); err != nil {
			stopAll(children)
			return nil, err
		}
		var args []string
		switch stream {
		case streamMicrophone:
			args = micArgs(out)
		case streamScreen:
			args = screenArgs(d.screenIndex, out)
		}
		cmd := exec.Command(d.ffmpeg, args...)
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		buf := &lockedBuffer{}
		cmd.Stderr = buf
		p := &execProc{cmd: cmd}
		if err := p.Start(); err != nil {
			stopAll(children)
			return nil, fmt.Errorf("start %s recorder: %w", stream, err)
		}
		children = append(children, newLiveChild(stream, p, buf))
	}
	return children, nil
}

// anyExit reports the first child to exit, via a channel buffered to the child
// count so late exits (after we begin stopping) never leak a goroutine.
func anyExit(children []*liveChild) <-chan *liveChild {
	ch := make(chan *liveChild, len(children))
	for _, c := range children {
		go func(c *liveChild) {
			<-c.done
			ch <- c
		}(c)
	}
	return ch
}

// sampleEarlyExits reports which children have already exited — their done
// channel already closed — at the moment this is called, and whether each
// such exit fell inside startupWindow. It must run before stopAll signals the
// survivors: once a live recorder receives SIGINT, its own clean shutdown
// becomes indistinguishable from a self-exit that happened moments earlier,
// so this is the last point at which the two can still be told apart. Both of
// Run's select cases call this before stopAll for that reason — a recorder
// that exits on its own gets the same diagnosis regardless of which case
// happened to observe the exit.
func sampleEarlyExits(children []*liveChild) (early map[*liveChild]bool, atStartupOf map[*liveChild]bool) {
	early = map[*liveChild]bool{}
	atStartupOf = map[*liveChild]bool{}
	for _, c := range children {
		select {
		case <-c.done:
			early[c] = true
			atStartupOf[c] = c.elapsed < startupWindow
		default:
		}
	}
	return early, atStartupOf
}

// onlyManifest reports whether dir contains nothing but manifest.json — i.e.
// no recorder ever wrote output to it. It fails safe: any error reading the
// directory (permissions, a concurrent removal) is treated as "not empty" so
// the caller never removes a session it cannot fully account for.
func onlyManifest(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if e.Name() != session.ManifestFile {
			return false
		}
	}
	return true
}

// stopAll asks every recorder to finalize its container before waiting for any.
func stopAll(children []*liveChild) {
	stopRecorders(children, stopGrace)
}

func stopRecorders(children []*liveChild, grace time.Duration) {
	var sent, stopped sync.WaitGroup
	sent.Add(len(children))
	stopped.Add(len(children))
	for _, c := range children {
		go func() {
			defer stopped.Done()
			_ = c.p.Signal(syscall.SIGINT)
			// Signal returns after dispatch, independently of the child's exit.
			// A slow dispatch must not consume another recorder's grace period.
			sent.Done()
			sent.Wait()
			waitForStop(c, grace)
		}()
	}
	stopped.Wait()
}

// printStatus reports what is recording and how to stop. The "say session
// start… Press Ctrl+C" banner only applies while something is actually
// running (running is the caller's own len(children) == 0 && srv == nil
// test, inverted): printing it unconditionally told an operator on a
// platform with no capture support and no -demo to speak into a session that
// had already finished, immediately above the Next block for a command that
// had already exited.
func printStatus(log io.Writer, recorders []string, demoOn bool, addr string, running bool) {
	if len(recorders) > 0 {
		fmt.Fprintf(log, "  recording   : %s\n", strings.Join(recorders, ", "))
	}
	if demoOn {
		fmt.Fprintf(log, "  demo url    : %s\n", demo.DisplayURL(addr))
	}
	if running {
		if contains(recorders, streamMicrophone) {
			fmt.Fprint(log, "\n  Say “session start” aloud, then think aloud while you work.\n")
		} else {
			fmt.Fprintln(log, "  Voice is optional. To include it, start an external recorder and say “session start” aloud.")
		}
		fmt.Fprint(log, "  Press Ctrl+C to stop.\n")
	}
}

// nextCommands is the pure downstream-command block, carrying the real session
// dir. With audio captured in place it offers `transcribe -session DIR` with no
// -audio flag, because transcribe reuses the session's audio.wav directly.
//
// With no audio.wav, the bare transcribe command is withheld (there is
// nothing for it to reuse) and replaced by guidance, which branches on
// capturePossible: a recorder blocked on its permission (capturePossible
// true — this platform has microphone capture, this run just did not get it)
// is told to re-run record after granting the permission; a platform with no
// capture support at all (capturePossible false — plan returned no
// recorders) is not, since there is no permission prompt to grant there and
// the operator would go looking for one that does not exist. Both cases can
// still transcribe an external recording via -audio.
func nextCommands(command, dir string, audioCaptured, capturePossible bool) string {
	if command == "" {
		command = "testimony"
	}
	prefix := "  " + command + " "
	dir = session.ShellPath(dir)
	lines := []string{"Next:"}
	if audioCaptured {
		lines = append(lines, prefix+"transcribe -session "+dir)
	} else {
		if capturePossible {
			lines = append(lines, "  No microphone recording. Check microphone access before you re-run record.")
		} else {
			lines = append(lines, "  Microphone capture is unavailable on this platform.")
		}
		lines = append(lines,
			"  To include voice, replace your-recording.m4a with your external recording.",
			prefix+"transcribe -session "+dir+" -audio your-recording.m4a",
			"",
			"  After transcription, or if you have captured interactions, run these commands.",
		)
	}
	lines = append(lines,
		prefix+"merge      -session "+dir,
		prefix+"report     -session "+dir,
	)
	return strings.Join(lines, "\n")
}

// contains reports whether s is in xs.
func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}
