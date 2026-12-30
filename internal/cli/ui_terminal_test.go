package cli

import (
	"strings"
	"testing"
)

const (
	faderTop    = "\n   ╻╋╻\n  ┃┃┃╋┃  "
	faderBottom = "\n   ┻┃╹\n"
)

func TestUILaunchBanner(t *testing.T) {
	const address = "http://local.test:41234"
	const root = "Alice's sessions/\x1b[2K\ntrial"
	const plainRoot = "Alice's sessions/[2Ktrial"
	const plain = "\n  Private  " + address + "\n  Library  " + plainRoot + "\n\n  Press Ctrl+C to stop.\n"
	const title = faderTop + "testimony open" + faderBottom
	for _, tc := range []struct {
		name, term, noColor, locale string
		tty                         bool
		want                        string
	}{
		{"no color", "xterm", "1", "en_GB.UTF-8", true, title + plain},
		{"dumb", "dumb", "", "en_GB.UTF-8", true, title + plain},
		{"ASCII", "xterm", "1", "C", true, "\n   |+|\n  |||+|  testimony open\n   +||\n" + plain},
		{"redirected", "xterm", "", "en_GB.UTF-8", false,
			address + "\nSession library: " + plainRoot + "\nKeep this link private. Press Ctrl+C to stop.\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TERM", tc.term)
			t.Setenv("NO_COLOR", tc.noColor)
			t.Setenv("LC_ALL", tc.locale)
			got := outputView(tc.tty, false).uiBanner(address, root)
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFaderColors(t *testing.T) {
	t.Setenv("TERM", "xterm")
	t.Setenv("LC_ALL", "en_GB.UTF-8")
	t.Setenv("NO_COLOR", "")
	v := outputView(true, false)
	for _, text := range []string{v.start(), v.uiBanner("address", "library")} {
		if strings.Count(text, "\x1b[1m╋\x1b[0m") != 2 || strings.Count(text, "\x1b[1m┻\x1b[0m") != 1 ||
			!strings.Contains(text, "\x1b[1;34m┃\x1b[0m\x1b[1;31m┃\x1b[0m\x1b[1;33m┃\x1b[0m") ||
			!strings.Contains(text, "\x1b[1;32m╹\x1b[0m") || !strings.Contains(text, "\x1b[1mtestimony\x1b[0m") {
			t.Errorf("expected three plain sliders on blue, red, yellow and green bars: %q", text)
		}
	}
	banner := v.uiBanner("address", "library")
	if !strings.Contains(banner, "\x1b[2mopen\x1b[0m") || !strings.HasSuffix(banner,
		"  Private  \x1b[36maddress\x1b[0m\n  Library  library\n\n  Press \x1b[1mCtrl+C\x1b[0m to stop.\n") {
		t.Errorf("launch colors: %q", banner)
	}
}

func TestTerminalTitles(t *testing.T) {
	t.Setenv("TERM", "xterm")
	t.Setenv("LANG", "")
	t.Setenv("LC_CTYPE", "")
	t.Setenv("NO_COLOR", "")
	dir := manifestOnlySession(t)
	for _, tc := range []struct {
		tty, noColor                   bool
		locale, compact, status, start string
	}{
		{true, false, "en_GB.UTF-8", "\n  \x1b[1;34m╻\x1b[0m\x1b[1;31m▂\x1b[0m\x1b[1;33m▔\x1b[0m\x1b[1;32m━\x1b[0m\x1b[1;34m╻\x1b[0m  \x1b[1mtestimony\x1b[0m", " \x1b[2mstatus\x1b[0m", ""},
		{true, true, "en_GB.UTF-8", "\n  ╻▂▔━╻  testimony", " status", faderTop + "testimony" + faderBottom},
		{true, true, "", "\n  ╻▂▔━╻  testimony", " status", faderTop + "testimony" + faderBottom},
		{true, true, "C", "\n  |_^-|  testimony", " status", "\n   |+|\n  |||+|  testimony\n   +||\n"},
		{false, false, "en_GB.UTF-8", "\n  testimony", " status", "\n  testimony\n"},
	} {
		t.Setenv("LC_ALL", tc.locale)
		view := outputView(tc.tty, tc.noColor)
		summary, err := view.sessionSummary(dir)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(summary, tc.compact+tc.status+"\n") {
			t.Errorf("status heading: %q", strings.Split(strings.TrimSpace(summary), "\n")[0])
		}
		if got := view.help(); !strings.HasPrefix(got, tc.compact+" <verb> [noun] [flags]\n") {
			t.Errorf("help heading: %q", strings.Split(strings.TrimSpace(got), "\n")[0])
		}
		if got := view.start(); tc.start != "" && !strings.HasPrefix(got, tc.start+"\n") {
			t.Errorf("start heading: %q", got)
		}
	}
}
