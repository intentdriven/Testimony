package coderefs

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/analyze"
	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
)

func BenchmarkRenderOverlappingWindows(b *testing.B) {
	benchmarkRenderWindows(b, true)
}

func BenchmarkRenderDisjointWindows(b *testing.B) {
	benchmarkRenderWindows(b, false)
}

func benchmarkRenderWindows(b *testing.B, overlap bool) {
	var findings, refs, entries strings.Builder
	for i := 1; i <= 60; i++ {
		at, id := 5, 1
		if !overlap {
			at, id = 30*i, i
		}
		fmt.Fprintf(&findings, `{"id":"F-%03d","type":"bug","t":%d,"quote":"Save did nothing","evidence":["utt-%03d"]}`+"\n", i, at+i%2, id)
		fmt.Fprintf(&refs, `{"id":"R-%03d","finding":"F-%03d","role":"owner","path":"source.go","line":8}`+"\n", i, i)
		if !overlap || i == 1 {
			fmt.Fprintf(&entries, `{"t":%d,"src":"speech","id":"utt-%03d","payload":{"text":"Save did nothing"}}`+"\n", at, id)
			for j := 1; j <= 100; j++ {
				fmt.Fprintf(&entries, `{"t":%d,"src":"event","id":"ev-%03d-%03d","payload":{"kind":"click","selector":"save-%03d","route":"settings"}}`+"\n", at-4+j/20, id, j, j)
			}
		}
	}
	dir := benchmarkIssueSession(b, findings.String(), refs.String(), entries.String())
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		out, err := Render(dir)
		if err != nil || strings.Count(out, "save-099") != 60 || strings.Count(out, "save-100") != 30 {
			b.Fatalf("render: %v", err)
		}
	}
}

func BenchmarkRenderLaterEvents(b *testing.B) {
	var findings, refs strings.Builder
	for i := 1; i <= 100; i++ {
		fmt.Fprintf(&findings, `{"id":"F-%03d","type":"bug","t":0,"quote":"Save did nothing","evidence":["utt-001"]}`+"\n", i)
		fmt.Fprintf(&refs, `{"id":"R-%03d","finding":"F-%03d","role":"owner","path":"source.go","line":8}`+"\n", i, i)
	}
	entries := `{"t":0,"src":"speech","id":"utt-001","payload":{"text":"Save did nothing"}}` + "\n" +
		strings.Repeat(`{"t":1,"src":"event","payload":{"kind":"click"}}`+"\n", 7000)
	dir := benchmarkIssueSession(b, findings.String(), refs.String(), entries)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		out, err := Render(dir)
		if err != nil || strings.Count(out, "(no interaction event precedes") != 100 {
			b.Fatalf("render: %v", err)
		}
	}
}

func benchmarkIssueSession(b *testing.B, findings, refs, entries string) string {
	b.Helper()
	dir := b.TempDir()
	if err := session.SaveManifest(dir, session.Manifest{Session: "fixture"}); err != nil {
		b.Fatal(err)
	}
	for name, body := range map[string]string{session.FindingsFile: findings, session.RefsFile: refs, session.TimelineFile: entries} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			b.Fatal(err)
		}
	}
	return dir
}

func BenchmarkIssueSteps(b *testing.B) {
	// One click at the finding, followed by ten seconds of interaction.
	entries := make([]timeline.Entry, 501)
	for i := range entries {
		entries[i] = timeline.Entry{T: float64(i) / 50, Src: "event", Payload: map[string]any{"kind": "click"}}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var got session.ModelDocument
		writeSteps(&got, stepPrefix(entries, 0), nil)
		if got.String() != "1. Click.\n" {
			b.Fatal(got.String())
		}
	}
}

func BenchmarkSnippet(b *testing.B) {
	dir := b.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "source.txt"), []byte(strings.Repeat("line of source code\n", 50000)), 0600); err != nil {
		b.Fatal(err)
	}
	root, err := newRepoRoot(dir)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if lines := snippet(root, Ref{Path: "source.txt", Line: 8}); len(lines) != 5 || !strings.HasPrefix(lines[2], ">    8") {
			b.Fatal(lines)
		}
	}
}

func TestCheckedAliasesUseOneSource(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "source"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "source", "settings.go"), []byte("one\ntwo\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("source", filepath.Join(dir, "alias")); err != nil {
		t.Fatal(err)
	}
	root, err := newRepoRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	counter := lineCounter{}
	for _, name := range []string{"source/settings.go", "alias/settings.go"} {
		full, clean, err := root.checkPath(name)
		if err != nil || clean != name {
			t.Fatalf("path %q: %q, %v", name, clean, err)
		}
		if n, err := counter.count(full); err != nil || n != 2 {
			t.Fatalf("count: %d, %v", n, err)
		}
	}
	if len(counter) != 1 {
		t.Fatalf("read one resolved file under %d keys", len(counter))
	}
}

func BenchmarkRejectOversizedSource(b *testing.B) {
	path := filepath.Join(b.TempDir(), "large.go")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		b.Fatal(err)
	}
	if err := os.Truncate(path, session.MaxJSONLBytes+1); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := countLines(path); err == nil {
			b.Fatal("accepted oversized source")
		}
	}
}

func BenchmarkCountSourceLines(b *testing.B) {
	path := filepath.Join(b.TempDir(), "source.txt")
	if err := os.WriteFile(path, []byte(strings.Repeat("line of source code\n", 100)), 0600); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if n, err := countLines(path); err != nil || n != 100 {
			b.Fatalf("got %d lines, %v", n, err)
		}
	}
}

func BenchmarkIssueTitle(b *testing.B) {
	f := analyze.Finding{Type: "bug", Quote: strings.Repeat("Save did nothing ", 1024)}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if !strings.HasSuffix(title(f), "…") {
			b.Fatal("missing ellipsis")
		}
	}
}
