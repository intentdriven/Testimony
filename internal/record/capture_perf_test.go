package record

import (
	"bytes"
	"strings"
	"testing"
)

func TestStderrRetainsFixedStorage(t *testing.T) {
	var buf lockedBuffer
	var src strings.Builder
	for _, text := range []string{
		strings.Repeat("a", stderrRetain), "αβ", strings.Repeat("xyz", 947),
		strings.Repeat("x", 2*stderrRetain+99), strings.Repeat("tail", 150),
	} {
		src.WriteString(text)
		if _, err := buf.Write([]byte(text)); err != nil {
			t.Fatal(err)
		}
		if size := cap(buf.buf.Bytes()); size > stderrRetain {
			t.Errorf("stderr retained %d bytes of storage, limit %d", size, stderrRetain)
		}
		if got, want := buf.tail(), "…"+src.String()[src.Len()-1200:]; got != want {
			t.Fatal("diagnostic tail differs after a window wrap")
		}
	}
}

func BenchmarkStderrProgress(b *testing.B) {
	var buf lockedBuffer
	buf.Write(bytes.Repeat([]byte("x"), stderrRetain))
	progress := []byte("frame=   42 fps=30 speed=   1x\r")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.Write(progress)
	}
}
