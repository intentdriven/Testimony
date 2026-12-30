package session_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/Testimony/internal/analyze"
	"github.com/intentdriven/Testimony/internal/coderefs"
	"github.com/intentdriven/Testimony/internal/drafttests"
	"github.com/intentdriven/Testimony/internal/session"
)

func TestReadersCountRawJSONLBytes(t *testing.T) {
	for _, tc := range []struct {
		name, end string
		tooBig    bool
	}{
		{"CRLF over by one byte", "\r\n ", true},
		{"unterminated at limit", "  ", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			block := strings.Repeat(" ", 65534)
			line := block + "\n "
			if tc.tooBig {
				line = block + "\r\n"
			}
			data := strings.Repeat(line, session.MaxJSONLBytes/65536-1) + block + tc.end
			path := filepath.Join(t.TempDir(), session.TimelineFile)
			if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
				t.Fatal(err)
			}
			check := func(name string, err error) {
				t.Helper()
				if tc.tooBig && (err == nil || !strings.Contains(err.Error(), "exceeds")) {
					t.Errorf("%s accepts %d bytes: %v", name, len(data), err)
				} else if !tc.tooBig && err != nil {
					t.Errorf("%s refuses %d bytes: %v", name, len(data), err)
				}
			}
			_, err := session.ReadJSONL[any](path)
			check(session.TimelineFile, err)
			_, _, _, err = analyze.ParseRecords(strings.NewReader(data), session.FindingsFile)
			check(session.FindingsFile, err)
			_, _, err = drafttests.ParseRecords(strings.NewReader(data), session.TestsFile)
			check(session.TestsFile, err)
			_, _, err = coderefs.ParseRecords(strings.NewReader(data), session.RefsFile)
			check(session.RefsFile, err)
		})
	}
}
