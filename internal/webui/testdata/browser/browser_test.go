// These acceptance tests run explicitly with go test ./internal/webui/testdata/browser.
// They use an installed Firefox with a disposable profile and a simulated microphone.
package browser

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/Testimony/examples"
	"github.com/intentdriven/Testimony/internal/sample"
	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/webui"
)

func TestBrowser(t *testing.T) {
	firefox, err := exec.LookPath("firefox")
	if err != nil && runtime.GOOS == "darwin" {
		firefox = "/Applications/Firefox.app/Contents/MacOS/firefox"
	}
	if firefox == "" {
		t.Fatal("Firefox is required for the browser checks")
	}
	script, err := os.ReadFile("checks.js")
	if err != nil {
		t.Fatal(err)
	}
	tools := t.TempDir()
	t.Setenv("PATH", tools+string(os.PathListSeparator)+os.Getenv("PATH"))
	// The browser exercises the real ASR adapter without a model download.
	model := filepath.Join(tools, "test.bin")
	if err := os.WriteFile(model, []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	const recognizer = `#!/bin/sh
test -s "$4" || exit 1
printf '%s' '{"transcription":[{"offsets":{"from":100,"to":550},"text":"Change theme."}]}' > "$7.json"
`
	if err := os.WriteFile(filepath.Join(tools, "whisper-cli"), []byte(recognizer), 0700); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ size, model, query string }{
		{"1440,900", model, ""},
		{"943,730", model, "?locked"},
		{"1130,782", model, "?switch"},
		{"1140,814", model, "?limits"},
		{"390,844", model, ""},
		{"320,640", filepath.Join(tools, "unavailable.bin"), "?setup"},
		{"414,860", filepath.Join(tools, "other.bin"), "?guide"},
		{"1024,800", model, "?nearby"},
		{"1180,820", model, "?screen"},
		{"820,720", model, "?webm"},
		{"720,832", model, "?clock"},
		{"384,820", model, "?interrupted"},
		{"1024,768", model, "?existing"},
		{"1080,762", model, "?writes"},
		{"1320,826", model, "?scale"},
		{"1160,760", model, "?navigation"},
		{"960,740", model, "?recognized"},
		{"1120,768", model, "?readiness"},
		{"1152,768", model, "?library"},
		{"1200,800", model, "?dark"},
		{"320,760", model, "?large"},
		{"901,768", model, "?contrast"},
		{"711,780", model, "?offset"},
		{"414,784", model, "?damaged"},
	} {
		t.Run(tc.size, func(t *testing.T) {
			// Only a synthetic stream is available in this profile.
			profile := t.TempDir()
			downloads := t.TempDir()
			browserPath := os.Getenv("PATH")
			// The guide must recognize changes made after the tab opens.
			if tc.query == "?screen" {
				bin := t.TempDir()
				program := strings.Replace(recognizer, "100,\"to\":550", "4100,\"to\":4500", 1)
				if err := os.WriteFile(filepath.Join(bin, "whisper-cli"), []byte(program), 0700); err != nil {
					t.Fatal(err)
				}
				t.Setenv("PATH", bin)
			}
			if tc.query == "?guide" {
				home := t.TempDir()
				t.Setenv("HOME", home)
				t.Setenv("PATH", home)
				if err := os.Mkdir(filepath.Join(home, "models"), 0700); err != nil {
					t.Fatal(err)
				}
			}
			prefs := `user_pref("media.navigator.streams.fake", true);
user_pref("media.navigator.permission.disabled", true);
user_pref("media.autoplay.default", 0);
user_pref("browser.shell.checkDefaultBrowser", false);
user_pref("datareporting.policy.dataSubmissionEnabled", false);
user_pref("browser.aboutwelcome.enabled", false);
user_pref("browser.download.folderList", 2);
user_pref("browser.download.useDownloadDir", true);
user_pref("browser.download.dir", ` + strconv.Quote(downloads) + `);
user_pref("browser.download.alwaysOpenPanel", false);
user_pref("browser.helperApps.neverAsk.saveToDisk", "audio/wav,video/webm,application/zip,text/markdown");
`
			switch tc.query {
			case "?contrast":
				prefs += `user_pref("ui.prefersContrast", 1);
user_pref("browser.display.document_color_use", 2);
`
				fallthrough
			case "?dark":
				prefs += `user_pref("layout.css.prefers-color-scheme.content-override", 0);
user_pref("ui.systemUsesDarkTheme", 1);
`
			case "?large":
				prefs += `user_pref("font.size.variable.x-western", 32);
user_pref("ui.prefersReducedMotion", 1);
`
			}
			if err := os.WriteFile(filepath.Join(profile, "user.js"), []byte(prefs), 0600); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
			defer cancel()
			finished := make(chan struct{})
			var result string
			var once sync.Once
			var libraryUnavailable atomic.Bool
			libraryUnavailable.Store(tc.query == "?setup")
			srv := httptest.NewUnstartedServer(nil)
			root := t.TempDir()
			if tc.query == "?offset" || tc.query == "?damaged" {
				s, err := sample.Create(root)
				if err != nil {
					t.Fatal(err)
				}
				files := []string{session.AudioFile}
				if tc.query == "?offset" {
					files = append(files, session.AudioOffsetFile)
				}
				for _, name := range files {
					if err := os.WriteFile(filepath.Join(s.Dir, name), []byte("incomplete"), 0600); err != nil {
						t.Fatal(err)
					}
				}
			}
			if tc.query == "?existing" || tc.query == "?navigation" || tc.query == "?switch" {
				for i, name := range []string{"Study A", "Study B"} {
					dir, err := session.Create(root, time.Unix(int64(i+1), 0), session.Manifest{App: name})
					if err != nil {
						t.Fatal(err)
					}
					if err := dir.Close(); err != nil {
						t.Fatal(err)
					}
					if tc.query == "?existing" && i == 1 {
						// CLI transcription writes a transcript before the user runs merge.
						audio, err := examples.Sample.ReadFile("sample-media/audio.wav")
						if err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(filepath.Join(dir.Name(), session.AudioFile), audio, 0600); err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(filepath.Join(dir.Name(), session.TranscriptFile), []byte(`{"id":"utt-001","t0":0,"t1":1,"text":"Settings."}`), 0600); err != nil {
							t.Fatal(err)
						}
					}
					if err := os.WriteFile(filepath.Join(dir.Name(), session.InteractionsFile), []byte(`{"t":3500,"kind":"click","text":"Save"}`), 0600); err != nil {
						t.Fatal(err)
					}
				}
			}
			app, err := webui.NewHandler(webui.Options{Root: root, Model: tc.model, Language: "en"}, srv.Listener.Addr().String())
			if err != nil {
				t.Fatal(err)
			}
			// Record only fixed labels. Repeated requests update the last
			// checkpoint without growing the trace or logging session names.
			start := time.Now()
			var mu sync.Mutex
			seen := map[string]bool{}
			var first []string
			var last string
			mark := func(name string) {
				mu.Lock()
				defer mu.Unlock()
				last = name + "+" + strconv.FormatInt(time.Since(start).Milliseconds(), 10)
				if !seen[name] {
					first = append(first, last)
					seen[name] = true
				}
			}
			srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/":
					mark("page")
					// The extra image defers the headless screenshot until the
					// assertions complete. The production page and code are embedded.
					page := httptest.NewRecorder()
					app.ServeHTTP(page, r)
					for k, v := range page.Header() {
						w.Header()[k] = v
					}
					io.WriteString(w, strings.Replace(page.Body.String(), "</body>", `<img hidden src="/wait" alt=""><script type="module" src="/checks.js"></script></body>`, 1))
				case "/api/unlock":
					if r.Header.Get("Origin") == srv.URL {
						mark("launch-origin")
					} else {
						mark("missing-origin")
					}
					app.ServeHTTP(w, r)
				case "/api/sessions":
					if r.Header.Get("Authorization") == "" {
						mark("locked")
					}
					mark("library")
					if libraryUnavailable.Swap(false) {
						http.Error(w, "Cannot read the session library.", 500)
						return
					}
					app.ServeHTTP(w, r)
				case "/wait":
					select {
					case <-finished:
						mark("release")
					case <-ctx.Done():
					case <-r.Context().Done():
					}
					w.WriteHeader(204)
				case "/checks.js":
					mark("checks")
					w.Header().Set("Content-Type", "text/javascript")
					w.Write(script)
				case "/fixture/engine", "/fixture/model", "/fixture/launch-model":
					if tc.query != "?guide" || r.Method != "POST" {
						http.NotFound(w, r)
						return
					}
					home := os.Getenv("HOME")
					var err error
					if r.URL.Path == "/fixture/engine" {
						err = os.Link(filepath.Join(tools, "whisper-cli"), filepath.Join(home, "whisper-cli"))
					} else if r.URL.Path == "/fixture/launch-model" {
						err = os.Rename(filepath.Join(home, "models", "ggml-tiny.en.bin"), tc.model)
					} else {
						path := filepath.Join(home, "models", "ggml-tiny.en.bin")
						if err = os.WriteFile(path, nil, 0600); err == nil {
							err = os.Truncate(path, 77704715)
						}
					}
					if err != nil {
						t.Error(err)
						w.WriteHeader(500)
						return
					}
					w.WriteHeader(204)
				case "/downloads":
					entries, err := os.ReadDir(downloads)
					if err != nil {
						t.Error(err)
					}
					w.Header().Set("Cache-Control", "no-store")
					for _, entry := range entries {
						if ext := filepath.Ext(entry.Name()); ext == ".md" || ext == ".zip" {
							if info, err := entry.Info(); err == nil && info.Size() > 0 {
								io.WriteString(w, entry.Name()+"\n")
							}
						}
					}
				case "/download.webm":
					w.Header().Set("Cache-Control", "no-store")
					http.ServeFile(w, r, filepath.Join(downloads, "screen.webm"))
				case "/download.wav":
					mark("recovery")
					w.Header().Set("Cache-Control", "no-store")
					http.ServeFile(w, r, filepath.Join(downloads, "recording.wav"))
				case "/result":
					b, err := io.ReadAll(io.LimitReader(r.Body, 4096))
					if err != nil {
						t.Error(err)
					}
					once.Do(func() { result = string(b); mark("result"); close(finished) })
					w.WriteHeader(204)
				default:
					if r.URL.Path == "/api/sample" {
						mark("sample")
					} else if strings.HasSuffix(r.URL.Path, "/audio") {
						mark("audio")
					}
					app.ServeHTTP(w, r)
				}
			})
			srv.Start()
			defer srv.Close()
			address := srv.URL + tc.query
			if tc.query != "?locked" {
				address = strings.Replace(app.AutomaticLaunchURL(), "/#", "/"+tc.query+"#", 1)
			}
			cmd := exec.CommandContext(ctx, firefox, "--headless", "--no-remote", "--profile", profile,
				"--screenshot", filepath.Join(profile, "render.png"), "--window-size", tc.size, address)
			// Keep the browser's profile registry separate from the user's.
			dir := t.TempDir()
			cmd.Env = append(os.Environ(), "PATH="+browserPath, "HOME="+dir, "MOZ_APP_DATA="+dir, "MOZ_LOCAL_APP_DATA="+dir)
			mark("launch")
			err = cmd.Run()
			mu.Lock()
			t.Logf("browser ms: %s; last %s; exit +%d", strings.Join(first, ", "), last, time.Since(start).Milliseconds())
			mu.Unlock()
			if err != nil {
				// The page can report a failed assertion before the browser
				// fails to finish its screenshot. Report both failures.
				if ctx.Err() != nil {
					err = ctx.Err()
				}
				t.Errorf("headless browser: %v", err)
			}
			select {
			case <-finished:
				if result != "PASS" {
					t.Fatalf("browser checks: %s", result)
				}
			default:
				if err == nil {
					t.Fatal("browser exited without a result")
				}
			}
		})
	}
}
