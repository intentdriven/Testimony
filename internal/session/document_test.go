package session

import (
	"fmt"
	"testing"
)

func TestModelDocumentBoundary(t *testing.T) {
	var doc ModelDocument
	fmt.Fprint(&doc, "abc")
	doc.WriteByte('d')
	doc.WriteString("e")
	if got, err := doc.Result(); err != nil || got != "abcde" {
		t.Fatalf("unexpected document %q, %v", got, err)
	}
	// Exercise the exact check performed by each writer without reserving
	// 64 MiB solely to verify the last byte.
	if !doc.allow((64<<20)-5) || doc.allow((64<<20)-4) {
		t.Fatal("expected 64 MiB inclusive")
	}
	fmt.Fprint(&doc, "more")
	doc.WriteByte('.')
	doc.WriteString("end")
	if got, err := doc.Result(); got != "" || err != ErrDocumentTooLarge || doc.Len() != 5 {
		t.Error("failed document kept writing or returned partial text")
	}
}
