package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/intentdriven/Testimony/internal/analyze"
	"github.com/intentdriven/Testimony/internal/coderefs"
	"github.com/intentdriven/Testimony/internal/drafttests"
	"github.com/intentdriven/Testimony/internal/session"
	"github.com/intentdriven/Testimony/internal/timeline"
	"github.com/intentdriven/Testimony/internal/transcribe"
)

type pendingReviews struct{ findings, tests, refs int }

// Use the same effective decisions as the three walks. A proposal count
// alone would send the reviewer back to a queue they have already finished.
func readPending(dir string, man session.Manifest) (pendingReviews, error) {
	var n pendingReviews
	_, findings, verdicts, err := analyze.Load(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return n, err
	}
	for _, s := range analyze.EffectiveStatus(findings, verdicts) {
		if s.Value == "unverified" {
			n.findings++
		}
	}
	drafts, decisions, err := drafttests.LoadForSession(dir, man)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return n, err
	}
	for _, s := range drafttests.EffectiveStatus(drafts, decisions) {
		if s.Value == "proposed" {
			n.tests++
		}
	}
	refs, judgments, err := coderefs.LoadForSession(dir, man)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return n, err
	}
	for _, s := range coderefs.EffectiveStatus(refs, judgments) {
		if s.Value == "proposed" {
			n.refs++
		}
	}
	return n, nil
}

func (n pendingReviews) next() string {
	switch {
	case n.findings > 0:
		return "review -guided"
	case n.tests > 0:
		return "review tests -guided"
	case n.refs > 0:
		return "review refs -guided"
	default:
		return ""
	}
}

// Evidence processing is independent of the three review walks. Inspect
// the timeline only when no pending proposal already gives us a next step.
func evidenceStep(dir string, m session.Manifest) (note, action string, err error) {
	ready, changed, err := analyze.TimelineStatus(dir, m)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", "", err
	}
	if ready {
		if changed {
			return "New evidence, merge replaces timeline", "merge", nil
		}
		return "Timeline ready", "report", nil
	}
	speech, events, err := timeline.CheckInputs(dir, m)
	if err != nil {
		return "", "", err
	}
	if speech == 0 {
		audio, err := recordedAudio(dir)
		if err != nil {
			return "", "", err
		}
		if audio {
			return "Audio ready", "transcribe", nil
		}
	}
	if speech != 0 || events != 0 {
		return "Evidence ready", "merge", nil
	}
	return "No evidence yet", "transcribe --help", nil
}

func recordedAudio(dir string) (bool, error) {
	f, err := session.OpenFileNoFollowRead(filepath.Join(dir, session.AudioFile))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.Size() == 0 {
		return false, err
	}
	_, err = transcribe.AudioOffset(dir)
	return err == nil, err
}

// A web project can have an unrelated manifest.json in its root.
func (v terminalView) open() int {
	m, err := session.LoadManifest(".")
	if errors.Is(err, os.ErrNotExist) || (err == nil && m.Session == "") {
		return writeDocument("", v.start())
	}
	if err != nil {
		return fail(err)
	}
	return v.showStatus(".")
}

func (v terminalView) showStatus(dir string) int {
	lock, err := session.LockPipeline(dir)
	if err != nil {
		return fail(err)
	}
	summary, err := v.sessionSummary(dir)
	lock.Close()
	if err != nil {
		return fail(err)
	}
	return writeDocument("", summary)
}

func (v terminalView) sessionSummary(dir string) (string, error) {
	m, err := session.LoadManifest(dir)
	if err != nil {
		return "", err
	}
	name := session.SafeText(m.Session)
	if strings.TrimSpace(name) == "" {
		return "", fmt.Errorf("status: missing session name in %s", session.ManifestFile)
	}
	n, err := readPending(dir, m)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\n  %s\n", v.title("status"))
	if context := v.context(m.App, m.Participant); context != "" {
		fmt.Fprintf(&b, "    %s\n", context)
	}
	action := n.next()
	heading := "Waiting for review"
	if action == "" {
		heading = "No pending reviews"
	}
	fmt.Fprintf(&b, "    %s\n\n  %s\n", name, heading)
	fmt.Fprintf(&b, "    Findings          %d\n    Test drafts       %d\n    Code references   %d\n", n.findings, n.tests, n.refs)
	if action == "" {
		note, next, err := evidenceStep(dir, m)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "\n  %s\n", note)
		action = next
		var output string
		switch action {
		case "transcribe":
			output = session.TranscriptFile
		case "merge":
			output = session.TimelineFile
		case "report":
			output = session.ReportFile
		}
		if output != "" {
			if _, err := session.OutputInfo(filepath.Join(dir, output)); err != nil {
				fmt.Fprintf(&b, "  Check write access to\n    %s and its folder\n", output)
				return b.String(), nil
			}
		}
	}
	cmd := followUpCommand(false) + " " + action
	if dir != "." && !strings.HasSuffix(action, " --help") {
		cmd = commandPath(cmd+" -session ", dir, "testimony_session")
	}
	b.WriteString(v.run(cmd))
	return b.String(), nil
}
