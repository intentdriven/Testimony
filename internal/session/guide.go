package session

import (
	"fmt"
	"strconv"
	"strings"
)

// Action labels start with their existing single-letter review shortcut.
type Action struct {
	Label, Meaning string
}

// Choice keeps the compact prompt unchanged unless the reviewer opts into
// the numbered guide. An empty choice always skips the current proposal.
func (p *Prompt) Choice(quick, question string, choices ...Action) (string, bool) {
	if !p.Guided {
		fmt.Fprint(p, quick)
		return p.Line()
	}
	fmt.Fprintf(p, "\n  %s\n\n", question)
	choices = append(choices, Action{"Skip", "Leave pending"}, Action{"Quit", "Finish review"})
	for i, a := range choices {
		fmt.Fprintf(p, "  %d  %-10s  %s\n", i+1, a.Label, a.Meaning)
	}
	for {
		fmt.Fprint(p, "\n  Choice  (? help, Enter skips)  ")
		answer, ok := p.Line()
		if !ok {
			return "", false
		}
		answer = strings.ToLower(strings.TrimSpace(answer))
		switch answer {
		case "":
			return "s", true
		case "?":
			fmt.Fprintln(p, "  Choose a number or first letter.\n  Check your choice before saving.\n  Skip and Quit leave it pending.")
			continue
		}
		for i, a := range choices {
			label := strings.ToLower(a.Label)
			if answer == label[:1] || answer == label || answer == strconv.Itoa(i+1) {
				return label[:1], true
			}
		}
		fmt.Fprintln(p, "  Choose a number from the list or ?.")
	}
}

// Confirm asks only after all fields and any duplicate target have been
// checked. Returning to the same proposal discards the tentative decision.
func (p *Prompt) Confirm(id, decision string) (save, quit bool) {
	if !p.Guided {
		return true, false
	}
	fmt.Fprintf(p, "\n  Save %s as %s?\n", SafeText(id), SafeText(decision))
	for {
		fmt.Fprint(p, "  y Save    b Back    q Quit  ")
		line, ok := p.Line()
		if !ok {
			return false, true
		}
		switch strings.ToLower(strings.TrimSpace(line)) {
		case "y", "yes":
			return true, false
		case "", "b", "back", "n", "no":
			return false, false
		case "q", "quit":
			return false, true
		default:
			fmt.Fprintln(p, "  Only y or yes saves. Enter goes back.")
		}
	}
}
