package main

import (
	"bytes"
	"context"
	"flag"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// A read-only file in place of stdout exercises a write error, but only
// descriptor 1 in a real child exercises the process's SIGPIPE behavior.
func TestClosedStdout(t *testing.T) {
	if os.Getenv("TESTIMONY_TEST_CLOSED_STDOUT") == "1" {
		os.Args = append([]string{"testimony"}, flag.Args()...)
		main()
		return
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"sample"}, "report.md"},
		{[]string{"version"}, "stdout"},
		{[]string{"demo", "-addr", ":0"}, "session"},
		{[]string{"ui", "-no-open"}, "ui"},
	} {
		t.Run(tc.args[0], func(t *testing.T) {
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer w.Close()
			if err := r.Close(); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			var msg bytes.Buffer
			cmd := exec.CommandContext(ctx, os.Args[0], append([]string{"-test.run=^TestClosedStdout$", "--"}, tc.args...)...)
			cmd.Env = []string{"TESTIMONY_TEST_CLOSED_STDOUT=1", "HOME=" + t.TempDir(), "PATH="}
			cmd.Stdout, cmd.Stderr = w, &msg
			err = cmd.Run()
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 1 ||
				!strings.Contains(msg.String(), "stdout") || !strings.Contains(msg.String(), tc.want) {
				t.Fatalf("closed stdout: %v, stderr %q", err, msg.String())
			}
		})
	}
}
