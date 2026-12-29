---
id: itd-2612281445272390
slug: command-help-gives-alice-a-short-way-to
spec_id: spc-2612281448034235
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-12]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
related_issues: [iss-2612281452297355, iss-2612281452311335, iss-2612281452316553, iss-2612281456356303, iss-2612281456372475, iss-2612281456384578, iss-2612281456386385, iss-2612281456393291, iss-2612281456406113, iss-2612281456400069, iss-2609120446224860, iss-2612281530448117]
---

# Find the right command and recover from a failed run

## Press Release

> Command help gives Alice a short way to inspect one operation and the exact next command after a run. “I can copy a suggestion even when I run Testimony from a checkout,” says Alice.

## Why This Matters

Commands that use another installation or lose a directory name make a correct session look missing. A broken output stream can also hide a saved file.

## Mechanism

The same flag definitions drive help and parsing, and the CLI prints paths from its actual invocation. A runnable hint in a fresh shell tests both assumptions.

## Scope Conditions

- POSIX command examples target local shells. A successful file write and successful delivery of its confirmation are two distinct outcomes. <!-- cond: cond-2612281448032771 -->

## Acceptance Criteria

- **Given** no session or capture tools, **when** Alice asks for help on a command or the version, **then** the CLI returns the requested text without creating a session.
- **Given** a recognised flag in place of a missing value or a corrupt inferred manifest, **when** the command starts, **then** it reports the problem before writing evidence.
- **Given** a custom executable and a directory containing shell punctuation, **when** Alice follows the suggested next step, **then** it reopens the intended session with the same executable.
- **Given** a failed output stream, **when** a document or confirmation cannot be delivered, **then** the command reports failure and identifies any work already saved.

## Planning basis

This is a retrospective plan for the local work based on `d48237e`. Its criteria describe observable outcomes. The comparison records the evidence and its limits separately.

## Decisions

Keep this intent separate from itd-12. Session inference chooses an existing session. Help and recovery have to work even when there is no session.

## Audit Notes

The fidelity review follows comparison with the working tree.

<!-- abcd-review: INGESTED receipt=rcp-cbf275fb4e5f -->
Fidelity review — receipt rcp-cbf275fb4e5f (verifier intent-auditor gpt-6).

Provenance: intent-auditor@gpt-6 · rubric_hash sha256:b81f033fe3ed82e2df7be84d53db417ca891ebc280b11f85a53501dfdc4007c2 · prompt_hash sha256:1da00c2ddfd9851a46a7ea4822fa3d8352fe74cd1e9e417edbed0d6e896d493c
Input attestations: diff:d48237e to local worktree, binary git diffs per cited path in sorted order including untracked files@sha256:a520d2f708671142d45de4e95ac4ee7365c1c067813ae7f3f5cd53359e45b2ff; snapshot:Local working files cited in this review, each once in sorted path order@sha256:0963ff6c78f369c2a79dfae1d9d16d94d7edb01311ae4164a721085265a7c209;

Acceptance rollup: MET 3 · MET_WITH_CONCERNS 1 · NOT_MET 0 · INCONCLUSIVE 0

Per-criterion verdicts:
- ac-1 — MET: Help uses the actual flag definitions. The recorded trial checks help and version shortcuts without a home directory or capture tools.
  evidence: internal/cli/cli.go:115 — "fs.PrintDefaults()"
  evidence: .abcd/development/research/2026-12-27-first-run-review.md:24 — "The global flags and per-command help return before any session work."
- ac-2 — MET: A recognised flag in place of a value gives a usage error. A damaged inferred manifest stops the command before an evidence write.
  evidence: internal/cli/cli.go:1231 — "needs a value before"
  evidence: internal/cli/cli.go:1443 — "return "", fail(manifestErr)"
- ac-3 — MET_WITH_CONCERNS: The shell trials cover punctuation and alternative executables. Ordinary relative paths still depend on the original working directory when a command is copied to another shell.
  evidence: .abcd/development/research/2026-12-27-first-run-review.md:22 — "The shell trials cover relative paths, spaces, apostrophes"
  evidence: internal/cli/cli.go:1257 — "if inSession && strings.ContainsRune(program, filepath.Separator) && !filepath.IsAbs(program) {"
- ac-4 — MET: A failed confirmation repeats the saved destination on standard error. The closed-pipe trial records a failure exit for undelivered output.
  evidence: internal/cli/cli.go:1111 — "fmt.Fprint(os.Stderr, summary)"
  evidence: .abcd/development/research/2026-12-27-first-run-review.md:25 — "The process returns 1, reports the failed write and identifies saved work."

Gap audit:
- honoured:
  - The sample suggestion includes the invoked executable and selected session.
    evidence: internal/cli/sample.go:34 — "followUpCommand(dir == "") + " draft-tests -render -session " + arg"
  - When the quote belongs to a foreign speech ID, the diagnostic identifies the affected utterance and the format analysis requires.
    evidence: internal/analyze/analyze_test.go:1630 — "func TestIngestExplainsForeignSpeechIDs"
    evidence: internal/analyze/validate.go:217 — "rerun testimony merge and update the citation"
- diverged:
  - A relative invocation can remain relative in the suggested command. Moving to another working directory can invalidate it.
    evidence: internal/cli/cli.go:1262 — "return commandPath("", program, "testimony_path")"
    evidence: internal/cli/getting_started_test.go:96 — "{"./testimony", "./testimony"}"
- missing: (none)

Scope-condition dispositions:
- cond-2612281448032771 — survived: The sample quotes the session argument for a local shell. A real pipe test checks the exit after a failed confirmation.
  evidence: internal/cli/sample.go:32 — "arg = session.ShellPath(dir)"
  evidence: cmd/testimony/main_test.go:47 — "cmd.ProcessState.ExitCode() != 1"
<!-- abcd-review-end receipt=rcp-cbf275fb4e5f -->

## Grounds

- pursued: First-time operators can recover by following the suggestion in a different shell. A command that depends on a previous working directory or consumes an unrelated flag would refute this.
