package tail

import "testing"

func TestIncrementalWrites(t *testing.T) {
	var sink Buffer
	var all []byte
	line := []byte("Transcribing part 1012 out of 4500.\n")
	for i := 0; i < 512; i++ {
		sink.Write(line)
		all = append(all, line...)
		if sink.Dropped() != (len(all) > Limit) {
			t.Fatalf("incorrect truncation indicator at %d bytes", len(all))
		}
	}
	for _, n := range []int{0, 23, Limit - 23, 1, 31, Limit - 7, Limit, Limit + 1, 7} {
		chunk := make([]byte, n)
		for i := range chunk {
			chunk[i] = byte((i + len(all)) % 251)
		}
		if wrote, err := sink.Write(chunk); wrote != len(chunk) || err != nil {
			t.Fatalf("write %d: %d, %v", n, wrote, err)
		}
		all = append(all, chunk...)
		got := sink.Bytes()
		if string(got) != string(all[max(0, len(all)-Limit):]) {
			t.Fatalf("wrong tail after %d bytes", len(all))
		}
		if cap(got) > Limit {
			t.Errorf("retaining %d bytes of storage with limit %d", cap(got), Limit)
		}
	}
}

func BenchmarkDiagnosticLines(b *testing.B) {
	line := []byte("Transcribing part 1012 out of 4500.\n")
	for i := 0; i < b.N; i++ {
		var sink Buffer
		for j := 0; j < 4096; j++ {
			sink.Write(line)
		}
		if len(sink.Bytes()) != Limit {
			b.Fatal("wrong tail size")
		}
	}
}
