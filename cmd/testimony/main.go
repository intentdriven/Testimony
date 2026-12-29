// Command testimony captures think-aloud test sessions and turns them into
// aligned, analysable records. See docs/ for the documentation.
package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/intentdriven/Testimony/internal/cli"
)

func main() {
	// Let stdout writes return EPIPE so the CLI can report saved files
	// and finish recording cleanup. Notify keeps the normal signal
	// disposition for external tools launched by the CLI.
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)
	os.Exit(cli.Run(os.Args[1:]))
}
