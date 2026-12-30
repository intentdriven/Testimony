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
	return TerminalText(text)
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

// TerminalText skips complete ANSI control sequences only. Both ESC [ and the C1
// CSI character introduce parameter bytes, intermediate bytes and a final byte.
func TerminalText(s string) string {
	if !strings.Contains(s, "\x1b[") && !strings.Contains(s, "\u009b") {
		return s
	}
	var out strings.Builder
	start := 0
	for i := 0; i+1 < len(s); i++ {
		if s[i:i+2] != "\x1b[" && s[i:i+2] != "\u009b" {
			continue
		}
		j := i + 2
		for j < len(s) && s[j] >= '0' && s[j] <= '?' {
			j++
		}
		for j < len(s) && s[j] >= ' ' && s[j] <= '/' {
			j++
		}
		if j == len(s) || s[j] < '@' || s[j] > '~' {
			continue
		}
		out.WriteString(s[start:i])
		start = j + 1
		i = j
	}
	if start == 0 {
		return s
	}
	out.WriteString(s[start:])
	return out.String()
}
