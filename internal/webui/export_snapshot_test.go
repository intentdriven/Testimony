package webui

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/intentdriven/Testimony/internal/session"
)

func TestReviewFileChangesBeforeSnapshot(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "review-")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString("reviewed"); err != nil {
		t.Fatal(err)
	}
	info, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	entry := archiveFile{name: session.TestsFile, file: f, info: info}
	// An editor that does not share the review lock changes the file
	// between the inventory check and the end of report rendering.
	if _, err := f.WriteAt([]byte("modified-longer"), 0); err != nil {
		t.Fatal(err)
	}
	if entry.pinPrefix() || entry.prefix != nil {
		t.Fatal("accepted an already edited prefix as the original")
	}
}

func TestExportInventoryChangesDuringPreparation(t *testing.T) {
	// A non-cooperating editor can change a pathname even while Testimony
	// holds the corresponding file descriptor and advisory lock.
	for _, change := range []string{"add findings", "replace findings", "remove audio", "edit timeline"} {
		t.Run(change, func(t *testing.T) {
			dir := t.TempDir()
			put := func(name, data string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			put(session.ManifestFile, `{"session":"example"}`)
			put(session.TimelineFile, "")
			put(session.AudioFile, "audio")
			if change == "replace findings" {
				put(session.FindingsFile, "")
			}
			var a sessionArchive
			defer a.close()
			if status := a.prepare(context.Background(), dir, "", false); status != http.StatusOK {
				t.Fatalf("initial snapshot: %d", status)
			}
			switch change {
			case "add findings", "replace findings":
				put("new", `{"id":"F-001","quote":"New finding","type":"bug","severity":2,"t":2}`)
				if err := os.Rename(filepath.Join(dir, "new"), filepath.Join(dir, session.FindingsFile)); err != nil {
					t.Fatal(err)
				}
			case "remove audio":
				if err := os.Rename(filepath.Join(dir, session.AudioFile), filepath.Join(dir, "backup")); err != nil {
					t.Fatal(err)
				}
			case "edit timeline":
				put(session.TimelineFile, "\n")
			}
			for _, stream := range []bool{false, true} {
				if status := a.prepareDownload(context.Background(), dir, stream); status != http.StatusConflict {
					t.Errorf("stream=%v, expected a conflict before sending the report, got %d", stream, status)
				}
			}
		})
	}
}

func TestArchivePreflightChecksInputsWithoutBuildingReport(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, session.ManifestFile), []byte(`{"session":"study"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, session.TimelineFile), []byte(`{"src":"speech","id":"utt-001","t":1,"payload":{"text":"Ready."}}`), 0600); err != nil {
		t.Fatal(err)
	}
	var preview sessionArchive
	defer preview.close()
	ctx := context.Background()
	if status := preview.prepare(ctx, dir, "", false); status != http.StatusOK {
		t.Fatalf("preview status %d", status)
	}
	for _, stream := range []bool{false, true} {
		var a sessionArchive
		defer a.close()
		if status := a.prepare(ctx, dir, preview.revision, stream); status != http.StatusOK {
			t.Fatalf("stream=%v: got status %d", stream, status)
		}
		if (a.report != "") != stream {
			t.Errorf("stream=%v: prepared %d bytes of Markdown", stream, len(a.report))
		}
	}
}
