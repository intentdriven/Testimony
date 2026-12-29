package main

import (
	"bufio"
	"bytes"
	"context"
	"flag"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestUILaunch(t *testing.T) {
	if os.Getenv("TESTIMONY_UI_CHILD") == "1" {
		os.Args = append([]string{"testimony"}, flag.Args()...)
		main()
		return
	}
	t.Run("default browser", func(t *testing.T) { checkUILaunch(t, true) })
	t.Run("no-open", func(t *testing.T) { checkUILaunch(t, false) })
}

func checkUILaunch(t *testing.T, open bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	root := filepath.Join(t.TempDir(), "Alice's sessions")
	tools := t.TempDir()
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	const stub = `#!/bin/sh
test "$#" = 1 || exit 1
printf '%s' "$1" > "$OPENED"
`
	if err := os.WriteFile(filepath.Join(tools, opener), []byte(stub), 0700); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(tools, "opened")
	args := []string{"-test.run=^TestUILaunch$", "--", "ui", "-out", root}
	if !open {
		args = append(args, "-no-open")
	}
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, os.Args[0], args...)
	cmd.Env = []string{"TESTIMONY_UI_CHILD=1", "HOME=", "PATH=" + tools, "OPENED=" + marker}
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cmd.Process.Signal(os.Interrupt)
		if err := cmd.Wait(); err != nil {
			t.Errorf("server exit: %v, %s", err, stderr.String())
		}
	}()
	reader := bufio.NewReader(stdout)
	line, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("no URL: %v", err)
	}
	url := strings.TrimSpace(line)
	if !strings.HasPrefix(url, "http://127.0.0.1:") {
		t.Fatalf("local URL: %q", url)
	}
	banner, err := reader.ReadString('\n')
	if err != nil || !strings.Contains(banner, root) {
		t.Errorf("missing library location: %q, %v", banner, err)
	}
	client := http.Client{Timeout: 5 * time.Second}
	for path, want := range map[string]string{"/": "<title>Testimony</title>", "/api/sessions": `"sessions":[]`} {
		response, err := client.Get(url + path)
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(response.Body)
		response.Body.Close()
		if err != nil || response.StatusCode != 200 || !bytes.Contains(b, []byte(want)) {
			t.Fatalf("%s returned %s: %.120s (%v)", path, response.Status, b, err)
		}
	}
	if open {
		for {
			opened, err := os.ReadFile(marker)
			if err == nil && string(opened) == url {
				break
			}
			select {
			case <-ctx.Done():
				t.Fatalf("browser opened %q, want %q: %v", opened, url, err)
			case <-time.After(10 * time.Millisecond):
			}
		}
	} else if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Error("browser started with -no-open")
	}
	if files, err := os.ReadDir(root); err != nil || len(files) > 0 {
		t.Errorf("unexpected evidence: %v, %v", files, err)
	}
}
