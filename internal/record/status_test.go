package record

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/Testimony/internal/session"
)

// Reject one status update even if subsequent writes would succeed.
type failStatusAt string

func (at failStatusAt) Write(p []byte) (int, error) {
	if strings.Contains(string(p), string(at)) {
		if at == "skipped" {
			return len(p) - 1, nil
		}
		return 0, io.ErrClosedPipe
	}
	return len(p), nil
}

type startupListener struct {
	net.Listener
	closed bool
}

func (l *startupListener) Close() error { l.closed = true; return nil }

func TestRunStartupStatusFailure(t *testing.T) {
	oldBind, oldStart := bindDemoFn, startRecordersFn
	t.Cleanup(func() { bindDemoFn, startRecordersFn = oldBind, oldStart })
	for _, tc := range []struct {
		goos, at string
		want     error
	}{{"darwin", "session dir", io.ErrClosedPipe}, {"linux", "skipped", io.ErrShortWrite}} {
		t.Run(tc.at, func(t *testing.T) {
			out := t.TempDir()
			ln := &startupListener{}
			bindDemoFn = func(string) (net.Listener, error) { return ln, nil }
			startRecordersFn = func(string, []string, io.Writer) ([]*liveChild, error) {
				t.Error("attempted capture after a startup write failed")
				return nil, errors.New("unexpected start")
			}
			err := Run(Options{Out: out, GOOS: tc.goos, Demo: true, Log: failStatusAt(tc.at)})
			if !errors.Is(err, tc.want) || !ln.closed {
				t.Errorf("listener closed = %v, error = %v", ln.closed, err)
			}
			if entries, err := os.ReadDir(out); err != nil || len(entries) != 0 {
				t.Errorf("unexpected session after startup failure: %v, %v", entries, err)
			}
		})
	}
}

func TestAudioRosterWriteFailurePreventsCapture(t *testing.T) {
	devices := captureDevices{mics: []string{"Microphone"}}
	_, err := devices.startRecorders(t.TempDir(), []string{streamMicrophone}, failStatusAt("audio inputs"))
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("expected to stop before launching a recorder, got %v", err)
	}
}

func TestRunStatusFailureFinalizesCapture(t *testing.T) {
	oldNotify, oldStart := notifyContext, startRecordersFn
	oldBind, oldServe, oldShutdown := bindDemoFn, serveDemoFn, shutdownDemoFn
	t.Cleanup(func() {
		notifyContext, startRecordersFn = oldNotify, oldStart
		bindDemoFn, serveDemoFn, shutdownDemoFn = oldBind, oldServe, oldShutdown
	})
	bindDemoFn = func(string) (net.Listener, error) { return nil, nil }
	serveDemoFn = func(net.Listener, string, string) (*http.Server, error) { return &http.Server{}, nil }
	for _, tc := range []struct {
		name, at       string
		early, missing bool
	}{
		{"running", "demo url", false, false},
		{"stopping", "\nstopping", false, false},
		{"next", "Next:", false, false},
		{"early exit", "Next:", true, false},
		{"two recorder failures", session.ScreenFile, true, false},
		{"missing audio", "\nstopping", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			notifyContext = func() (context.Context, context.CancelFunc) { return ctx, cancel }
			var dir string
			proc := newFakeProc(syscall.SIGINT)
			video := tc.at == session.ScreenFile
			startRecordersFn = func(path string, _ []string, _ io.Writer) ([]*liveChild, error) {
				dir = path
				if !tc.missing {
					if err := os.WriteFile(filepath.Join(dir, session.AudioFile), []byte("recording"), 0o600); err != nil {
						t.Fatal(err)
					}
				}
				if tc.early {
					proc.exitOnce.Do(func() { close(proc.exit) })
				} else if tc.at != "demo url" {
					cancel() // take the Ctrl+C path for final status writes
				}
				children := []*liveChild{newLiveChild(streamMicrophone, proc, &lockedBuffer{})}
				if video {
					children = append(children, newLiveChild(streamScreen, newFakeProc(syscall.SIGINT), &lockedBuffer{}))
				}
				return children, nil
			}
			stops := 0
			shutdownDemoFn = func(*http.Server) error { stops++; return nil }
			err := Run(Options{Out: t.TempDir(), GOOS: "darwin", Demo: true, Video: video, Log: failStatusAt(tc.at)})
			if !errors.Is(err, io.ErrClosedPipe) || !strings.Contains(err.Error(), dir) {
				t.Errorf("want write failure and saved session path, got %v", err)
			}
			if ctx.Err() == context.DeadlineExceeded || stops != 1 || !reflect.DeepEqual(proc.sent(), []os.Signal{syscall.SIGINT}) {
				t.Errorf("expected immediate clean stop, context %v, demo stops %d, signals %v", ctx.Err(), stops, proc.sent())
			}
			if tc.missing || tc.early {
				if err == nil || !strings.Contains(err.Error(), streamMicrophone) {
					t.Errorf("lost recorder diagnosis: %v", err)
				}
			}
			if video && (err == nil || !strings.Contains(err.Error(), session.ScreenFile)) {
				t.Errorf("lost screen diagnosis: %v", err)
			}
			if b, err := os.ReadFile(filepath.Join(dir, session.AudioFile)); !tc.missing && (err != nil || string(b) != "recording") {
				t.Errorf("capture = %q, %v", b, err)
			}
		})
	}
}

func TestRunNextWriteFailureWithoutCapture(t *testing.T) {
	out := t.TempDir()
	err := Run(Options{Out: out, GOOS: "linux", Log: failStatusAt("Next:")})
	sessions, readErr := os.ReadDir(out)
	if readErr != nil || len(sessions) != 1 || !errors.Is(err, io.ErrClosedPipe) || !strings.Contains(err.Error(), sessions[0].Name()) {
		t.Fatalf("want write failure naming the created session, got %v, sessions %v, %v", err, sessions, readErr)
	}
}
