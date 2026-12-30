package transcribe

// probeHeadRetain bounds ffprobe output even with an oversized tag.
const probeHeadRetain = 1 << 20

// headSink keeps the first probeHeadRetain bytes. Truncated JSON takes
// the same fallback as a missing creation_time tag.
type headSink struct {
	buf []byte
}

func (s *headSink) Write(p []byte) (int, error) {
	n := len(p)
	if room := probeHeadRetain - len(s.buf); room > 0 {
		if len(p) > room {
			p = p[:room]
		}
		s.buf = append(s.buf, p...)
	}
	return n, nil
}

func (s *headSink) bytes() []byte { return s.buf }
