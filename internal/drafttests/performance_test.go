package drafttests

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/analyze"
	"github.com/intentdriven/Testimony/internal/session"
)

func benchmarkSession(b *testing.B, n int) string {
	b.Helper()
	dir := b.TempDir()
	if err := session.SaveManifest(dir, session.Manifest{Session: "fixture"}); err != nil {
		b.Fatal(err)
	}
	var findings, drafts strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&findings, `{"id":"F-%03d","type":"bug","t":5,"quote":"Save did nothing","evidence":["utt-001"]}`+"\n", i)
		fmt.Fprintf(&findings, `{"kind":"verdict","finding":"F-%03d","verdict":"confirmed"}`+"\n", i)
		fmt.Fprintf(&drafts, `{"id":"T-%03d","finding":"F-%03d","severity":3,"title":"Save","steps":["Click save"]}`+"\n", i, i)
		fmt.Fprintf(&drafts, `{"kind":"decision","test":"T-%03d","decision":"accepted"}`+"\n", i)
	}
	for name, body := range map[string]string{session.FindingsFile: findings.String(), session.TestsFile: drafts.String()} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			b.Fatal(err)
		}
	}
	return dir
}

func BenchmarkDraftEligibility(b *testing.B) {
	dir := benchmarkSession(b, 750)
	findings, verdicts, err := analyze.LoadFindings(dir)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		selected, status := analyze.ConfirmedFindings(findings, verdicts, nil)
		if len(selected) != len(findings) || status[selected[0].ID].Value != "confirmed" {
			b.Fatal("missing confirmed findings")
		}
	}
}

func BenchmarkRenderManyDrafts(b *testing.B) {
	dir := benchmarkSession(b, 750)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		out, err := Render(dir)
		if err != nil || strings.Count(out, "(bug, severity 3)") != 750 {
			b.Fatalf("render: %v", err)
		}
	}
}

func BenchmarkEmitOverlappingWindows(b *testing.B) {
	dir := benchmarkSession(b, 60)
	var rows strings.Builder
	rows.WriteString(`{"t":5,"src":"speech","id":"utt-001","payload":{"text":"Save did nothing"}}` + "\n")
	for i := 1; i <= 100; i++ {
		fmt.Fprintf(&rows, `{"t":5,"src":"event","id":"ev-%03d","payload":{"kind":"click","selector":"save","route":"settings"}}`+"\n", i)
	}
	if err := os.WriteFile(filepath.Join(dir, session.TimelineFile), []byte(rows.String()), 0600); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		out, err := EmitRequest(dir, 10)
		if err != nil || strings.Count(out, `"id":"ev-100"`) != 60 {
			b.Fatalf("emit: %v", err)
		}
	}
}

func BenchmarkVerifyDraft(b *testing.B) {
	dir := benchmarkSession(b, 750)
	data, err := os.ReadFile(filepath.Join(dir, session.TestsFile))
	if err != nil {
		b.Fatal(err)
	}
	body := string(data)
	drafts, _, err := Load(dir)
	if err != nil {
		b.Fatal(err)
	}
	last := drafts[len(drafts)-1]
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := verifyTarget(strings.NewReader(body), Decision{Test: last.ID}, last, ""); err != nil {
			b.Fatal(err)
		}
	}
}
