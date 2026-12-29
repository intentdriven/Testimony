// Package sample materializes the embedded example as an ordinary session.
package sample

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/intentdriven/Testimony/examples"
	"github.com/intentdriven/Testimony/internal/report"
	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
)

// Result describes the files produced by Create.
type Result struct {
	Dir            string
	Speech, Events int
}

// Create runs the normal pipeline in a new directory, preserving earlier reviews.
func Create(root string) (Result, error) {
	return create(root, examples.Sample)
}

func create(root string, source fs.FS) (result Result, err error) {
	root, err = session.PrepareRoot(root)
	if err != nil {
		return Result{}, fmt.Errorf("create sample root: %w (choose a writable directory with -out DIR)", err)
	}
	// The library ignores dot directories. Keep the complete build on the
	// same filesystem so one rename publishes the session to all readers.
	stage, err := os.MkdirTemp(root, ".sample-")
	if err != nil {
		return Result{}, fmt.Errorf("create sample: %w (choose a writable directory with -out DIR)", err)
	}
	defer func() {
		if err != nil {
			os.RemoveAll(stage)
		}
	}()

	files, err := fs.ReadDir(source, "sample-session")
	if err != nil {
		return Result{}, err
	}
	// The embedded manifest, test drafts and references share this exact
	// JSON string. The generated basename contains only sample- and digits.
	name := strings.TrimPrefix(filepath.Base(stage), ".")
	id := []byte(`"` + name + `"`)
	for _, file := range files {
		data, err := fs.ReadFile(source, "sample-session/"+file.Name())
		if err != nil {
			return Result{}, err
		}
		switch file.Name() {
		case session.ManifestFile, session.TestsFile, session.RefsFile:
			data = bytes.ReplaceAll(data, []byte(`"sample-session"`), id)
		}
		if err := session.WriteFileNoFollow(filepath.Join(stage, file.Name()), data, 0o600); err != nil {
			return Result{}, err
		}
	}
	for _, file := range []string{session.AudioFile, session.ScreenWebMFile} {
		if err := copyRecording(source, stage, file); err != nil {
			return Result{}, err
		}
	}
	speech, events, err := timeline.Merge(stage)
	if err != nil {
		return Result{}, err
	}
	md, err := report.Render(stage, report.DefaultWindow)
	if err != nil {
		return Result{}, err
	}
	path := filepath.Join(stage, session.ReportFile)
	if err := session.WriteStringAtomicNoFollow(path, md, 0o644); err != nil {
		return Result{}, err
	}
	dir := filepath.Join(root, name)
	if err := os.Rename(stage, dir); err != nil {
		return Result{}, fmt.Errorf("publish sample: %w", err)
	}
	return Result{Dir: dir, Speech: speech, Events: events}, nil
}

// Stream the embedded recordings so each sample request only needs a small
// copy buffer, regardless of the length of the demonstration.
func copyRecording(source fs.FS, dir, name string) error {
	in, err := source.Open("sample-media/" + name)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := session.OpenFileNoFollow(filepath.Join(dir, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	return err
}
