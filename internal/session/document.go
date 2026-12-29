package session

import (
	"errors"
	"strings"
)

// ModelDocument builds a complete request or issue draft. Evidence windows
// can overlap heavily, so bounding the input files alone does not bound the
// result. A failed document never returns a partial string.
type ModelDocument struct {
	buf strings.Builder
	err error
}

const maxDocumentBytes = 64 << 20

// ErrDocumentTooLarge indicates that a complete model document cannot fit.
var ErrDocumentTooLarge = errors.New("generated document exceeds 64 MiB. Narrow the evidence window where available or use a shorter session")

func (d *ModelDocument) allow(n int) bool {
	if n > maxDocumentBytes-d.buf.Len() {
		d.err = ErrDocumentTooLarge
	}
	return d.err == nil
}

func (d *ModelDocument) Write(p []byte) (int, error) {
	if !d.allow(len(p)) {
		return 0, d.err
	}
	return d.buf.Write(p)
}

func (d *ModelDocument) WriteString(s string) (int, error) {
	if !d.allow(len(s)) {
		return 0, d.err
	}
	return d.buf.WriteString(s)
}

func (d *ModelDocument) WriteByte(b byte) error {
	if !d.allow(1) {
		return d.err
	}
	return d.buf.WriteByte(b)
}

func (d *ModelDocument) Grow(n int) {
	if d.err == nil {
		d.buf.Grow(min(n, maxDocumentBytes-d.buf.Len()))
	}
}

func (d *ModelDocument) Len() int   { return d.buf.Len() }
func (d *ModelDocument) Cap() int   { return d.buf.Cap() }
func (d *ModelDocument) Err() error { return d.err }

func (d *ModelDocument) String() string {
	if d.err != nil {
		return ""
	}
	return d.buf.String()
}

func (d *ModelDocument) Result() (string, error) {
	return d.String(), d.err
}
