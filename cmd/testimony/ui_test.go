package main

import (
	"bufio"
	"bytes"
	"context"
	"flag"
	"io"
	"net/http"
	"net/url"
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
	args := []string{"-test.run=^TestUILaunch$", "--", "open", "-out", root}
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
	link, err := url.Parse(strings.TrimSpace(line))
	if err != nil || link.Scheme != "http" || link.Hostname() != "127.0.0.1" || link.Port() == "" || link.Path != "/" || link.RawQuery != "" || link.User != nil {
		t.Fatal("expected a private loopback link")
	}
	origin := "http://" + link.Host
	access, ok := strings.CutPrefix(link.Fragment, "access=")
	if !ok || access == "" {
		t.Fatal("missing private link fragment")
	}
	banner, err := reader.ReadString('\n')
	if err != nil || !strings.Contains(banner, root) {
		t.Errorf("missing library location: %q, %v", banner, err)
	}
	client := http.Client{Timeout: 5 * time.Second}
	check := func(method, path, key string, status int, contains string) {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, method, origin+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		if key != "" {
			req.Header.Set("Authorization", "Bearer "+key)
		}
		if method == http.MethodPost {
			req.Header.Set("Origin", origin)
		}
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != status || !bytes.Contains(body, []byte(contains)) {
			t.Fatalf("%s %s: unexpected response (status %d, read error %v)", method, path, res.StatusCode, err)
		}
	}
	check("GET", "/", "", 200, "<title>Testimony</title>")
	check("GET", "/api/sessions", "", 401, "")
	check("GET", "/api/sessions", access, 200, `"sessions":[]`)
	if open {
		for {
			opened, err := os.ReadFile(marker)
			if err == nil && len(opened) > 0 {
				ticket, ok := strings.CutPrefix(string(opened), origin+"/#launch=")
				if !ok || ticket == "" || strings.Contains(ticket, access) {
					t.Fatal("expected a separate automatic launch link")
				}
				check("POST", "/api/unlock", ticket, 200, `"access":"`+access+`"`)
				check("POST", "/api/unlock", ticket, 401, "")
				break
			}
			select {
			case <-ctx.Done():
				t.Fatal("browser did not receive a launch link")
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
