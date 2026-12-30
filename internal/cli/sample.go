package cli

import (
	"fmt"
	"path/filepath"

	"github.com/intentdriven/Testimony/internal/sample"
	"github.com/intentdriven/Testimony/internal/session"
)

func createSample(root string) (string, error) {
	result, err := sample.Create(root)
	if err != nil {
		return "", err
	}
	dir := result.Dir
	library := session.ShellPath(filepath.Dir(dir))
	path := filepath.Join(dir, session.ReportFile)
	summary := fmt.Sprintf("Created a sample session with %d utterances and %d events.\n\n", result.Speech, result.Events)
	if session.SafeText(dir) != dir {
		// A terminal cannot display the parent faithfully. The generated
		// name is printable and the shell can pass the working directory.
		summary += fmt.Sprintf("Run these commands inside %s under your chosen output directory.\n\n", filepath.Base(dir))
		// Expand the parent before go -C changes the working directory.
		dir, path, library = "", session.ReportFile, `"$PWD/.."`
	}
	summary += fmt.Sprintf("Play the narrated screen recording\n  %s open -out %s\n  In the library, search for %s and choose Watch screen.\n\n",
		followUpCommand(dir == ""), library, filepath.Base(result.Dir))
	return summary + fmt.Sprintf("Read the report\n  cat %s\n\nView the accepted test cases\n  %s\n",
		session.ShellPath(path), sampleRenderCommand(dir)), nil
}

func sampleRenderCommand(dir string) string {
	arg := `"$PWD"`
	if dir != "" {
		arg = session.ShellPath(dir)
	}
	return followUpCommand(dir == "") + " draft tests -render -session " + arg
}
