// Package tail keeps a bounded diagnostic window of a subprocess's output.
package tail

// Limit caps the retained window in bytes.
const Limit = 8 << 10

// Buffer is a circular writer. Its zero value is ready to use.
// Callers must synchronize concurrent reads and writes.
type Buffer struct {
	buf     [Limit]byte
	next    int
	dropped bool
}

// Write accepts the full stream, overwriting the oldest bytes when full.
func (b *Buffer) Write(p []byte) (int, error) {
	n := len(p)
	if n > Limit-b.next {
		b.dropped = true
	}
	if n >= Limit {
		b.next = copy(b.buf[:], p[n-Limit:])
		return n, nil
	}
	written := copy(b.buf[b.next:], p)
	b.next += written
	if written < n {
		b.next = copy(b.buf[:], p[written:])
	}
	return n, nil
}

// Dropped reports whether any of the prefix was discarded.
func (b *Buffer) Dropped() bool { return b.dropped }

// Bytes returns the retained suffix in stream order, valid until the next
// Write. Only a wrapped window needs to be copied.
func (b *Buffer) Bytes() []byte {
	if !b.dropped || b.next == Limit {
		return b.buf[:b.next]
	}
	out := make([]byte, Limit)
	n := copy(out, b.buf[b.next:])
	copy(out[n:], b.buf[:b.next])
	return out
}
