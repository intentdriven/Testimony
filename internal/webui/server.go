// Package webui serves Testimony's embedded interface on this computer.
package webui

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/intentdriven/Testimony/internal/session"
)

// Options contains settings chosen by the operator at launch.
type Options struct {
	Root, Model, Language string
	NoOpen                bool
}

// Run keeps the session library available until interrupted.
func Run(opts Options, banner func(address, root string) string) error {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer ln.Close()
	opts.Root, err = session.PrepareRoot(opts.Root)
	if err != nil {
		return fmt.Errorf("open library: %w (choose a directory with -out DIR)", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	host := ln.Addr().String()
	handler, err := NewHandler(opts, host)
	if err != nil {
		return fmt.Errorf("create private link: %w", err)
	}
	srv := &http.Server{
		Handler:           handler,
		BaseContext:       func(net.Listener) context.Context { return ctx },
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 2 * time.Minute, IdleTimeout: 60 * time.Second,
	}
	address := handler.LaunchURL()
	if _, err := fmt.Fprint(os.Stdout, banner(address, opts.Root)); err != nil {
		return fmt.Errorf("write stdout: %w", err)
	}
	if !opts.NoOpen {
		go openBrowser(ctx, handler.AutomaticLaunchURL())
	}
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		<-ctx.Done()
		drain, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(drain); err != nil {
			srv.Close()
		}
	}()
	err = srv.Serve(ln)
	stop()
	<-ended
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func openBrowser(ctx context.Context, address string) {
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	if err := exec.CommandContext(ctx, opener, address).Run(); err != nil && ctx.Err() == nil {
		fmt.Fprintln(os.Stderr, "Open the URL above in a browser on this computer.")
	}
}

//go:embed assets/*
var assets embed.FS

const page = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Testimony</title>
<link rel="stylesheet" href="/app.css">
<script type="module" src="/app.js"></script>
</head>
<body><main id="app">Opening Testimony…</main></body>
</html>`

type library struct {
	opts   Options
	access *Handler
	speech sync.Mutex
}

// NewHandler restricts the embedded app and the session API to the local
// origin printed at launch. No directory on disk is exposed as a file server.
func NewHandler(opts Options, host string) (*Handler, error) {
	h, err := newAccess(host)
	if err != nil {
		return nil, err
	}
	lib := &library{opts: opts, access: h}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, page)
	})
	for _, name := range []string{"app.js", "ui.js", "timeline.js", "findings.js", "capture.js", "mic.js", "screen.js", "webm.js", "replay.js", "export.js", "setup.js", "app.css"} {
		data, err := assets.ReadFile("assets/" + name)
		if err != nil {
			panic(err)
		}
		contentType := "text/javascript; charset=utf-8"
		if name == "app.css" {
			contentType = "text/css; charset=utf-8"
		}
		mux.HandleFunc("GET /"+name, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", contentType)
			w.Write(data)
		})
	}
	api := http.NewServeMux()
	mux.HandleFunc("POST /api/unlock", h.unlock)
	mux.Handle("/api/", h.authorize(api))
	api.HandleFunc("GET /api/speech", func(w http.ResponseWriter, r *http.Request) {
		sendJSON(w, lib.speechState())
	})
	api.HandleFunc("GET /api/sessions", lib.list)
	api.HandleFunc("POST /api/sessions", lib.create)
	api.HandleFunc("POST /api/sessions/{id}/transcribe", lib.withSession(lib.transcribe))
	api.HandleFunc("GET /api/sessions/{id}/audio", lib.withSession(lib.audio))
	api.HandleFunc("GET /api/sessions/{id}/video", lib.withSession(lib.video))
	api.HandleFunc("POST /api/sample", lib.sample)
	api.HandleFunc("GET /api/sessions/{id}", lib.withSession(lib.detail))
	api.HandleFunc("GET /api/sessions/{id}/report", lib.withSession(lib.export))
	api.HandleFunc("GET /api/sessions/{id}/export", lib.withSession(lib.previewExport))
	api.HandleFunc("GET /api/sessions/{id}/archive", lib.withSession(lib.archive))
	api.HandleFunc("POST /api/sessions/{id}/review", lib.withSession(lib.review))
	api.HandleFunc("POST /api/sessions/{id}/merge", lib.withSession(lib.merge))
	api.HandleFunc("GET /api/sessions/{id}/analysis", lib.withSession(lib.analysis))
	api.HandleFunc("POST /api/sessions/{id}/findings", lib.withSession(lib.ingest))
	h.serve = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("Cache-Control", "no-store")
		header.Set("Content-Security-Policy", "default-src 'self'; object-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'; media-src 'self' blob:")
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("Referrer-Policy", "no-referrer")
		header.Set("Cross-Origin-Resource-Policy", "same-origin")
		header.Set("Cross-Origin-Opener-Policy", "same-origin")
		origin := r.Header.Get("Origin")
		if r.Host != host || ((origin != "" || r.Method != "GET" && r.Method != "HEAD") && origin != "http://"+host) {
			http.Error(w, "Open Testimony using the address in the terminal.", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
	return h, nil
}

// Downloads are already rendered. Supply the byte count up front to
// avoid framing the response in chunks or copying the whole document.
func sendDocument(w http.ResponseWriter, r *http.Request, mediaType, name, text string) {
	w.Header().Set("Content-Type", mediaType+"; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("Content-Length", strconv.Itoa(len(text)))
	if r.Method == http.MethodHead {
		return
	}
	// CopyN allows the HTTP writer to pull bounded blocks even when
	// the reader implements WriterTo with a single large string write.
	io.CopyN(w, strings.NewReader(text), int64(len(text)))
}

// readFormObject accepts a single bounded object with the same strict
// field and duplicate-key checks as an individual model answer record.
func readFormObject(r io.Reader, limit int64, dst any) bool {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil || int64(len(data)) > limit {
		return false
	}
	data = bytes.Trim(data, " \t\r\n")
	return len(data) > 0 && data[0] == '{' && json.Valid(data) && session.DecodeAnswerRecord(data, dst) == nil
}

func sendJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
