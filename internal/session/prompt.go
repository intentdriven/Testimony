package session

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Prompt keeps a review walk's display and answers together. A failed
// display must stop the next answer, even if it is already buffered.
type Prompt struct {
	Guided bool // use numbered choices and explicit confirmation
	in     *bufio.Reader
	out    io.Writer
	err    error
}

func NewPrompt(in io.Reader, out io.Writer) *Prompt {
	return &Prompt{in: bufio.NewReader(in), out: out}
}

func (p *Prompt) Write(b []byte) (int, error) {
	if p.err != nil {
		return 0, p.err
	}
	n, err := p.out.Write(b)
	if err != nil {
		p.err = fmt.Errorf("write review output: %w", err)
	}
	return n, p.err
}

// Line preserves an ordinary review's final answer on normal EOF. Guided
// review requires Enter so losing input cannot submit a partial confirmation.
func (p *Prompt) Line() (string, bool) {
	if p.err != nil {
		return "", false
	}
	line, err := p.in.ReadString('\n')
	if errors.Is(err, io.EOF) {
		if line == "" || p.Guided {
			fmt.Fprintln(p, "\n(end of input) stopping.")
			return "", false
		}
	} else if err != nil {
		p.err = fmt.Errorf("read review input: %w", err)
		return "", false
	}
	return line, true
}

func (p *Prompt) Err() error { return p.err }

// ConfirmReview identifies the saved decision if its acknowledgement
// fails, so the operator knows that another append is unnecessary.
func ConfirmReview(w io.Writer, status string) error {
	if _, err := fmt.Fprintln(w, status); err != nil {
		return fmt.Errorf("%s (confirmation failed: %w)", strings.TrimSpace(status), err)
	}
	return nil
}
