---
id: itd-2612281446385526
slug: a-compact-session-summary-shows-alice
spec_id: spc-2612281448085519
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2612281445272390, itd-2612281443293716, itd-2612281445295177, itd-12]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
related_issues: [iss-2612281458008454, iss-2612281458000881, iss-2612281513062221, iss-2612281513064830, iss-2612281527212864, iss-2612281527212888, iss-2612281527226662, iss-2612281530453902]
---

# See the next action and review evidence in the terminal

## Press Release

> A compact session summary shows Alice what needs attention and one command to run. Optional guided review explains the choices before saving a decision. “I can try the sample and finish a review without memorising flags,” says Alice.

## Why This Matters

A long flag list hides the next useful action. A persistent second library adds overhead when the reviewer already has a session directory.

## Mechanism

A small read-only summary and an opt-in, line-based interview reuse the existing session and decision machinery. A pipe that unexpectedly reads input or a choice that saves by accident would disprove the design.

## Scope Conditions

- The human view targets interactive terminals with a plain-text fallback. Explicit commands, document output, review corrections by ID and the local browser remain available. <!-- cond: cond-2612281448080873 -->

## Acceptance Criteria

- **Given** an interactive terminal outside a session, **when** Alice runs `testimony`, **then** a compact start view offers the offline sample and explains where to find the browser and command help without creating files.
- **Given** the embedded sample in a session directory, **when** Alice requests `testimony status`, **then** the summary shows two pending findings, no pending test drafts, one pending reference and a runnable review command.
- **Given** a recording or partially processed session, **when** Alice checks its status, **then** the command distinguishes missing evidence, available work and read errors and suggests a valid next action without changing files.
- **Given** an interactive review queue, **when** Alice opts into `review -guided`, **then** one choice is explained at a time, saving requires explicit confirmation and going back, skipping, quitting or ending input adds no decision.
- **Given** a pipe or a plain terminal, **when** Alice uses the CLI in a script or disables colour, **then** existing automation retains its stream and exit conventions and the plain text conveys every action.

## Planning basis

The maintainer selects the compact summary and optional guided review on 28 December 2026. The initial comparison predates the implementation of this surface.

## Decisions

Keep this intent separate from itd-2612281445272390. Command help explains syntax. Status describes the current evidence, and guided review adds a confirmation step.

## Audit Notes

The fidelity review follows comparison with the working tree.

<!-- abcd-review: INGESTED receipt=rcp-198b99fe98d0 -->
Fidelity review — receipt rcp-198b99fe98d0 (verifier intent-auditor gpt-6).

Provenance: intent-auditor@gpt-6 · rubric_hash sha256:b81f033fe3ed82e2df7be84d53db417ca891ebc280b11f85a53501dfdc4007c2 · prompt_hash sha256:5cee0addea4bc8ca31b32d9137b0146f3d2869a9ac4eae80ffee7de3fc88f220
Input attestations: diff:d48237e to local worktree, binary git diffs per cited path in sorted order including untracked files@sha256:172867edce98264255d4a9805737ef3aa9919cedf7d14f755102260526421067; snapshot:Local working files cited in this review, each once in sorted path order@sha256:b4798edd720686a21b99f470e5c62a4f9191884d969e50beafeb5f0f7db0a23f;

Acceptance rollup: MET 5 · MET_WITH_CONCERNS 0 · NOT_MET 0 · INCONCLUSIVE 0

Per-criterion verdicts:
- ac-1 — MET: Outside a session the terminal offers the offline sample, the browser and command help. The start test checks that the directory stays unchanged.
  evidence: internal/cli/terminal.go:90 — "exe+" ui", exe+" help") + v.run(exe+" sample")"
  evidence: internal/cli/status_test.go:292 — "(tc.manifest == "" && len(files) > 0)"
  evidence: internal/cli/cli.go:97 — "return outputView(true, false).open()"
- ac-2 — MET: The sample shows two findings, no drafts and one reference awaiting review. The suggestion opens the findings queue in the selected session.
  evidence: internal/cli/status_test.go:35 — "Findings 2\n Test drafts 0\n Code references 1"
  evidence: internal/cli/status.go:57 — "return "review -guided""
  evidence: internal/cli/cli.go:135 — "return outputView(terminal(os.Stdout), *noColor).showStatus(sess)"
- ac-3 — MET: With no review pending, status selects help, transcription, merge or report from the available files. A busy session or damaged input produces a diagnostic and no misleading summary.
  evidence: internal/cli/status.go:77 — "speech, events, err := timeline.CheckInputs(dir, m)"
  evidence: internal/cli/status_test.go:135 — "if code != 1 || out != "" || !strings.Contains(msg, "busy")"
- ac-4 — MET: All three walks ask for explicit confirmation. Back discards the choice. Skip, quit and end of input leave the current item pending. The draft preview precedes confirmation.
  evidence: internal/session/guide.go:64 — "case "y", "yes":"
  evidence: internal/drafttests/review_test.go:706 — "preview < 0 || check <= preview || saved <= check"
  evidence: internal/cli/cli.go:1058 — "Guided: *guided,"
- ac-5 — MET: A redirected bare command writes usage to standard error and exits 2. Guided review refuses piped answers without consuming them. The same counts and action remain visible in plain text.
  evidence: internal/cli/status_test.go:168 — "if code != 2 || out != "" || msg != usage"
  evidence: internal/cli/terminal.go:41 — "term != "dumb" && os.Getenv("NO_COLOR") == "" && tty"

Gap audit:
- honoured:
  - A copied suggestion preserves the executable and session arguments even when both paths contain non-printing characters.
    evidence: internal/cli/status_test.go:204 — "exec.Command("/bin/sh", "-c", cmd).CombinedOutput()"
    evidence: internal/cli/status_test.go:205 — "[]string{program, "review", "-guided", "-session", dir, ""}"
  - The guide checks the final duplicate target. A reference left at the confirmation prompt remains proposed when input ends.
    evidence: internal/review/review_test.go:1288 — "Save F-002 as duplicate of F-001?"
    evidence: internal/coderefs/review_test.go:298 — "decisions["R-002"].Value != "proposed""
  - The summary checks the relevant files for its next action. It reads the source streams only when no review is pending and the timeline is empty or absent.
    evidence: internal/cli/status.go:157 — "if action == "" {"
    evidence: internal/cli/status.go:75 — "return "Timeline ready", "report", nil"
  - Status checks raw timestamps, conflicting IDs and the size of the wrapped timeline before recommending a merge.
    evidence: internal/cli/status_test.go:346 — "func TestStatusChecksMergedSize"
    evidence: internal/timeline/timeline.go:625 — "checkSize(man.T0EpochMS, utts, ints)"
  - Each queue preserves the original bytes when a confirmation cannot be displayed.
    evidence: internal/review/review_test.go:1308 — "func TestGuidedReviewDelegatesWithoutImplicitSaves"
    evidence: internal/review/review_test.go:1330 — "Out: failPrompt("y Save")"
  - The command honours the flag and environment even on a colour-capable terminal.
    evidence: internal/cli/status_test.go:365 — "func TestStatusColorRequiresAnEnabledTerminal"
  - The same command passes guided review to all three writers. Each waits for confirmation after constructing the decision.
    evidence: internal/review/review.go:330 — "prompt.Confirm(f.ID, decision)"
    evidence: internal/coderefs/review.go:188 — "prompt.Confirm(ref.ID, rec.Decision)"
    evidence: internal/drafttests/review.go:340 — "prompt.Confirm(d.ID, rec.Decision)"
- diverged: (none)
- missing: (none)

Scope-condition dispositions:
- cond-2612281448080873 — survived: The guide requires a terminal for both streams. Ordinary review, direct decisions, document output and the browser keep their own entry points.
  evidence: internal/cli/terminal.go:32 — "terminal(os.Stdin) && terminal(os.Stdout)"
  evidence: internal/session/guide.go:18 — "fmt.Fprint(p, quick)"
<!-- abcd-review-end receipt=rcp-198b99fe98d0 -->

## Grounds

- pursued: One next command and an optional explanation should help a new reviewer finish a decision. An unrequested prompt, a saved answer on Enter or an unusable suggestion would refute this.
