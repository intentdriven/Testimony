package timeline

import (
	"maps"
	"strings"
)

// TerminalOutputKind identifies the events reserved for imported terminal output.
const TerminalOutputKind = "terminal_output"

// DisplayText removes terminal formatting before the destination applies its
// own escaping. Speech and other interactions keep their original text.
func (e Entry) DisplayText() string {
	text, _ := e.Payload["text"].(string)
	if e.Src != "event" || e.Payload["kind"] != TerminalOutputKind {
		return text
	}
	return stripTerminalControls(text)
}

// ForDisplay returns a read-only row for a model request. Evidence windows
// can share rows, so copy only those whose text actually changes.
func (e *Entry) ForDisplay() *Entry {
	raw, _ := e.Payload["text"].(string)
	if raw == "" {
		return e
	}
	text := e.DisplayText()
	if text == raw {
		return e
	}
	view := *e
	view.Payload = maps.Clone(e.Payload)
	view.Payload["text"] = text
	return &view
}

// Strip only complete CSI and OSC sequences within one terminal row. Both
// introducers have a two-byte ESC form and a two-byte UTF-8 C1 form.
func stripTerminalControls(s string) string {
	if !strings.Contains(s, "\x1b") && !strings.Contains(s, "\xc2") {
		return s
	}
	var out strings.Builder
	start := 0
	for i := 0; i+1 < len(s); i++ {
		j := i + 2
		switch s[i:j] {
		case "\x1b[", "\u009b":
			for j < len(s) && s[j] >= '0' && s[j] <= '?' {
				j++
			}
			for j < len(s) && s[j] >= ' ' && s[j] <= '/' {
				j++
			}
			if j == len(s) || s[j] < '@' || s[j] > '~' {
				continue
			}
			j++
		case "\x1b]", "\u009d":
			n := oscLength(s[j:])
			if n == 0 {
				continue
			}
			j += n
		default:
			continue
		}
		out.WriteString(s[start:i])
		start = j
		i = j - 1
	}
	if start == 0 {
		return s
	}
	out.WriteString(s[start:])
	return out.String()
}

// OSC carries metadata such as window titles and link destinations. Stop
// at a line boundary or another escape so an unfinished command neither
// hides later output nor causes repeated scans of the rest of the line.
func oscLength(s string) int {
	for i, r := range s {
		switch r {
		case '\a':
			return i + 1
		case '\u009c':
			return i + 2
		case '\x1b':
			if i+1 < len(s) && s[i+1] == '\\' {
				return i + 2
			}
			return 0
		case '\n', '\r', '\x18', '\x1a', '\u009b', '\u009d':
			return 0
		}
	}
	return 0
}
