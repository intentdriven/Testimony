package cli

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"unicode/utf8"
	"unsafe"

	"github.com/intentdriven/Testimony/internal/session"
)

// A character device alone can be /dev/null. Only the new interactive
// surfaces require a real terminal on both sides. Ordinary review keeps
// its documented character-device and EOF behavior.
func terminal(f *os.File) bool {
	raw, err := f.SyscallConn()
	if err != nil {
		return false
	}
	var ok bool
	err = raw.Control(func(fd uintptr) {
		// TIOCGWINSZ writes the same four uint16 fields on macOS and Linux.
		var size [4]uint16
		_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, syscall.TIOCGWINSZ, uintptr(unsafe.Pointer(&size)))
		ok = errno == 0
	})
	return err == nil && ok
}

func interactive() bool { return terminal(os.Stdin) && terminal(os.Stdout) }

type terminalView struct {
	tty, color, ascii bool
	divider           string
}

func outputView(tty, noColor bool) terminalView {
	term := os.Getenv("TERM")
	v := terminalView{
		tty:     tty,
		color:   tty && !noColor && term != "" && term != "dumb" && os.Getenv("NO_COLOR") == "",
		divider: " · ",
	}
	for _, key := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if s := os.Getenv(key); s != "" {
			if !strings.Contains(strings.ToLower(strings.ReplaceAll(s, "-", "")), "utf8") {
				v.divider = " / "
				v.ascii = true
			}
			break
		}
	}
	return v
}

func (v terminalView) paint(attr, s string) string {
	if !v.color {
		return s
	}
	return "\x1b[" + attr + "m" + s + "\x1b[0m"
}

// Limit decorative labels to the narrow layout. Reserve space for the
// participant, and keep session names, paths and commands intact.
func (v terminalView) context(app, participant string) string {
	const budget = 40 - 4
	clip := func(s string, limit int) string {
		if len(s) <= limit {
			return s
		}
		// A byte budget is conservative for wide text and never cuts a rune.
		n := limit - len("...")
		for !utf8.RuneStart(s[n]) {
			n--
		}
		return strings.TrimSpace(s[:n]) + "..."
	}
	app = strings.TrimSpace(session.SafeText(app))
	participant = strings.TrimSpace(session.SafeText(participant))
	if app == "" || participant == "" {
		return clip(app+participant, budget)
	}
	participant = clip(participant, budget/2)
	return clip(app, budget-len(v.divider)-len(participant)) + v.divider + participant
}

func (v terminalView) run(cmd string) string {
	return "\n  " + v.paint("1", "Run") + " " + v.paint("36", cmd) + "\n"
}

func (v terminalView) wordmark(command string) string {
	title := v.paint("1", "testimony")
	if command != "" {
		title += " " + v.paint("2", command)
	}
	return title
}

// The bars take the colours of the four abcd letters from left to right, with
// blue again at the end.
const (
	markBlue   = "1;34"
	markRed    = "1;31"
	markYellow = "1;33"
	markGreen  = "1;32"
)

// Keep help and status on one line, with the same low, high, middle
// slider positions as the full mark.
func (v terminalView) title(command string) string {
	title := v.wordmark(command)
	if !v.tty {
		return title
	}
	rail, sliders := "╻", "▂▔━"
	if v.ascii {
		rail, sliders = "|", "_^-"
	}
	side := v.paint(markBlue, rail)
	s := []rune(sliders)
	return side + v.paint(markRed, string(s[0])) + v.paint(markYellow, string(s[1])) +
		v.paint(markGreen, string(s[2])) + side + "  " + title
}

func (v terminalView) bannerTitle(command string) string {
	title := v.wordmark(command)
	if !v.tty {
		return title
	}
	top, side, end := "╻", "┃", "╹"
	cross, foot := "╋", "┻"
	if v.ascii {
		top, side, end = "|", "|", "|"
		cross, foot = "+", "+"
	}
	// A terminal's background is unknown. Bold text in its own colour stands
	// out from the coloured bars on either a light or a dark one.
	slider := func(s string) string { return v.paint("1", s) }
	return " " + v.paint(markRed, top) + slider(cross) + v.paint(markGreen, top) + "\n" +
		"  " + v.paint(markBlue, side) + v.paint(markRed, side) + v.paint(markYellow, side) +
		slider(cross) + v.paint(markBlue, side) + "  " + title + "\n" +
		"   " + slider(foot) + v.paint(markYellow, side) + v.paint(markGreen, end)
}

func (v terminalView) uiBanner(address, root string) string {
	root = session.SafeText(root)
	if !v.tty {
		// Scripts read the URL from the first line.
		return fmt.Sprintf("%s\nSession library: %s\nKeep this link private. Press Ctrl+C to stop.\n", address, root)
	}
	return fmt.Sprintf("\n  %s\n\n  Private  %s\n  Library  %s\n\n  Press %s to stop.\n",
		v.bannerTitle("open"), v.paint("36", address), root, v.paint("1", "Ctrl+C"))
}

func (v terminalView) help() string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n  %s <verb> [noun] [flags]\n", v.title(""))
	group := func(label string) { fmt.Fprintf(&b, "\n%s\n", v.paint("1", label)) }
	row := func(name, description string) {
		fmt.Fprintf(&b, "  %s  %s\n", v.paint("36", fmt.Sprintf("%-13s", name)), description)
	}

	group("Start")
	row("sample", "Create a narrated offline session")
	row("open", "Open the local session library")
	row("status", "Show the next step")

	group("Capture")
	row("record", "Record on macOS with a microphone")
	row("record clicks", "Capture demo clicks without a microphone")
	row("import", "Import terminal output from asciinema")
	row("transcribe", "Turn speech into text locally")
	row("merge", "Combine speech and actions on a timeline")

	group("Review")
	row("report", "Write a Markdown report")
	row("analyze", "Prepare a request for findings")
	row("review", "Review findings, tests or refs")
	row("draft tests", "Request tests for confirmed findings")
	row("map code", "Request source locations for findings")
	b.WriteByte('\n')
	row("--help", "Show flags for a command: testimony record --help")
	row("--version", "Print the version")
	return b.String()
}

func (v terminalView) start() string {
	exe := followUpCommand(false)
	root := ""
	if _, err := defaultSessionRoot(); err != nil {
		root = " -out ./sessions"
	}
	return fmt.Sprintf("\n  %s\n\n  Try an offline sample\n  Open the browser    %s\n  Explore commands    %s\n", v.bannerTitle(""), exe+" open"+root, exe+" --help") + v.run(exe+" sample"+root)
}
