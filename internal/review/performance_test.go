package review

import (
	"fmt"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/analyze"
	"github.com/intentdriven/Testimony/internal/coderefs"
	"github.com/intentdriven/Testimony/internal/drafttests"
	"github.com/intentdriven/Testimony/internal/session"
)

// Hand-edited files can carry metadata with a name used by a different
// record kind. Preserve the per-kind reader's treatment of those fields.
func TestReviewReadsOnlyFieldsOfSelectedRecord(t *testing.T) {
	findings := `{"id":"F-001","t":0,"verdict":42,"evidence":["utt-001"]}` + "\n" +
		`{"kind":"verdict","finding":"F-001","verdict":"confirmed","quote":42}` + "\n" +
		`{"kind":"provenance","backend":"local","id":42}`
	p, f, v, err := analyze.ParseRecords(strings.NewReader(findings), session.FindingsFile)
	if err != nil || p == nil || p.Backend != "local" || len(f) != 1 || len(v) != 1 || f[0].T != 0 || v[0].Finding != f[0].ID || v[0].Verdict != "confirmed" || len(f[0].Evidence) != 1 {
		t.Errorf("incorrect findings %+v, verdicts %+v, provenance %+v: %v", f, v, p, err)
	}
	drafts := `{"id":"T-001","severity":2,"steps":["Save"],"edit":"note"}` + "\n" +
		`{"kind":"decision","test":"T-001","decision":"edited","steps":1,"edit":{"title":"Save"}}`
	d, decisions, err := drafttests.ParseRecords(strings.NewReader(drafts), session.TestsFile)
	if err != nil || len(d) != 1 || d[0].Severity != 2 || len(d[0].Steps) != 1 || len(decisions) != 1 || decisions[0].Test != d[0].ID || decisions[0].Edit == nil {
		t.Errorf("incorrect drafts %+v and decisions %+v: %v", d, decisions, err)
	}
	refs := `{"id":"R-001","path":"save.go","decision":42}` + "\n" +
		`{"kind":"decision","ref":"R-001","decision":"accepted","line":"note"}`
	r, accepted, err := coderefs.ParseRecords(strings.NewReader(refs), session.RefsFile)
	if err != nil || len(r) != 1 || r[0].Path != "save.go" || len(accepted) != 1 || accepted[0].Ref != r[0].ID || accepted[0].Decision != "accepted" {
		t.Errorf("incorrect references %+v and decisions %+v: %v", r, accepted, err)
	}
	// A second type error on the record's own fields still matters.
	bad := `{"kind":"decision","line":"note","ref":42,"decision":"accepted"}`
	if _, _, err := coderefs.ParseRecords(strings.NewReader(bad), session.RefsFile); err == nil || !strings.Contains(err.Error(), "refs.jsonl:1") {
		t.Errorf("expected a line-specific error on ref: %v", err)
	}
}

// Reviews read each record family on entry and again under the append lock.
// Include both the initial proposals and a decision for each one.
func BenchmarkReviewRecords(b *testing.B) {
	const n = 750
	var findings, drafts, refs strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&findings, `{"id":"F-%03d","t":5,"type":"bug","severity":3,"quote":"Save did nothing","evidence":["utt-001"],"ui":{"selector":"#save"}}`+"\n", i)
		fmt.Fprintf(&drafts, `{"id":"T-%03d","severity":3,"finding":"F-%03d","title":"Save","steps":["Open","Click Save"]}`+"\n", i, i)
		fmt.Fprintf(&refs, `{"id":"R-%03d","finding":"F-%03d","path":"save.go","line":%d,"role":"handler"}`+"\n", i, i, i)
	}
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&findings, `{"kind":"verdict","finding":"F-%03d","verdict":"confirmed","at":"2026-07-17"}`+"\n", i)
		fmt.Fprintf(&drafts, `{"kind":"decision","test":"T-%03d","decision":"edited","edit":{"title":"Save failed"}}`+"\n", i)
		fmt.Fprintf(&refs, `{"kind":"decision","ref":"R-%03d","decision":"accepted","at":"2026-07-17"}`+"\n", i)
	}
	b.Run("Findings", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, f, v, err := analyze.ParseRecords(strings.NewReader(findings.String()), session.FindingsFile)
			if err != nil || len(f) != n || len(v) != n || v[0].Finding != f[0].ID {
				b.Fatal("incorrect finding records", err)
			}
		}
	})
	b.Run("Drafts", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			d, v, err := drafttests.ParseRecords(strings.NewReader(drafts.String()), session.TestsFile)
			if err != nil || len(d) != n || len(v) != n || v[0].Test != d[0].ID || v[n-1].Edit == nil {
				b.Fatal("incorrect test records", err)
			}
		}
	})
	b.Run("References", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			r, v, err := coderefs.ParseRecords(strings.NewReader(refs.String()), session.RefsFile)
			if err != nil || len(r) != n || len(v) != n || v[0].Ref != r[0].ID || r[n-1].Line != n {
				b.Fatal("incorrect reference records", err)
			}
		}
	})
}
