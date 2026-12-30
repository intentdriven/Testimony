<!-- BEGIN ABCD -->
<!--
  Managed by abcd (Agent-Based Configuration for Development).
  Do NOT hand-edit content inside the abcd-managed fences — `/abcd:ahoy`
  silently overwrites this block on drift (per itd-3). Per-repo rule
  customisation goes in <repo>/.abcd/rules.json instead, and machine-wide
  customisation in ~/.abcd.noindex/rules.json.
-->

## abcd rule loader

This repository uses the abcd modular rules loader. On `UserPromptSubmit`, a hook
recall-matches the prompt against keyword triggers declared in the plugin-bundled
default domains, the machine's `~/.abcd.noindex/rules.json` and `<repo>/.abcd/rules.json`,
and injects only the matched domain rules, then the memory it recalls —
instead of the full ruleset every turn.
A prompt that matches no domain injects no rules. Output stays under the host's
10,000-character cap: a domain that does not fit shrinks to its first rule or the
command alone, or waits a turn.

- Inspect rules: `abcd rules` renders the active set; `abcd rules <DOMAIN>`
  (case-insensitive) scopes to one domain.
- Per-repo overrides: edit `<repo>/.abcd/rules.json`. It is
  `{"schema_version": 1, "disabled": false, "domains": {}}` — add a domain key to
  override a default per-field (e.g. `{"ROADMAP": {"state": "dormant"}}` silences
  it while keeping its rules) or to declare a custom domain
  (`{"recall": [...], "rules": [...]}`). A domain left with no rules at all
  (`{"rules": []}`, or a custom domain declared without any) is SKIPPED with a
  diagnostic on stderr naming it — it would otherwise inject a heading-only
  block, which reads as a domain that says nothing. The rest of the file still
  loads; `{"state": "dormant"}` is the way to silence a domain deliberately.
- Machine-wide overrides: `~/.abcd.noindex/rules.json` takes the same schema and holds
  the conventions shared by every repo on the machine. The layers apply in
  order — bundled defaults, then `~/.abcd.noindex/rules.json`, then
  `<repo>/.abcd/rules.json` — each replacing a field wholesale, so the repo wins
  a field both set and a repo `dormant` state or kill switch holds against a
  user layer. The file is read only when it is a regular file this account owns
  that no one else can write, within 256 KiB; a file failing that, or failing to
  parse or validate, fails the load loudly and the hook injects nothing. Absent,
  it costs nothing and nothing is created; a `HOME` or `~/.abcd.noindex` this account
  cannot search reads as absent. A dotfiles-symlinked `~/.abcd.noindex` can never host
  a `rules.json`: the file is refused behind a symlinked `~/.abcd.noindex`, and only a
  symlinked `~/.abcd.noindex` with no `rules.json` in it is spared, reading as absent.
- Provenance: a domain an override names (rules replaced, state changed, or a
  custom domain) renders as `## NAME (user override)` or
  `## NAME (repo override)`, after the last layer that named it, wherever it
  appears: the injected block, `abcd rules`, and the hook's diagnostic;
  `abcd rules --json` carries `"source": "user"` or `"source": "repo"` for it
  and `"source": "bundled"` for an untouched default.
- Kill switch: set `"disabled": true` at the top of `.abcd/rules.json`; at the
  top of `~/.abcd.noindex/rules.json` it silences every repo on the machine, and no repo
  file re-enables it.
- Foreign-uid roots: the loader and the shell guard read `.abcd/` from the
  repository root resolved for the session, never from a directory above the
  working tree. Where git cannot answer for that tree — a checkout owned by
  another uid, a container bind mount — the root is recovered from the `.git`
  marker instead, and a root the caller does not own is REFUSED: the session
  takes its own working directory as the root, nothing above it is read, and one
  line on stderr names what was refused. The refusal bounds the walk, not the
  working directory: a `.abcd/` there is still read, so a session started AT the
  refused root reads that root's configuration, over `~/.abcd.noindex/rules.json` for
  the rules. Re-admit such a checkout deliberately, from
  an account you control:
  `mkdir -p ~/.abcd.noindex && printf '%s\n' '<checkout>' >> ~/.abcd.noindex/trusted-roots`
  (one absolute path per line; `#` starts a comment). Only your home declares
  it — a file inside the checkout can never vouch for the checkout.
- Explicit activation: start a prompt with `*<DOMAIN>` (e.g. `*COMMITTING`,
  `*PII`) to inject that domain unconditionally — overrides a `dormant` state,
  but never the kill switch.

### Default domains

`COMMITTING`, `DOCUMENTATION`, `ROADMAP`, `ISSUES`, `INTENTS`, `LIFEBOAT`, `PII`,
`OPINIONS`, `LOAD`, `SHELL`, `GRILL`, `SCRATCH`, `LEAVING`, `ANSWERING`. Each carries recall keywords and rules, bundled in the
binary; a repo overrides them per-field via `.abcd/rules.json`.
`OPINIONS` points at the canonical conventions under
`.abcd/development/principles/` rather than copying them. `LOAD` carries the
trust rule for load experiments: one owned process group killed together through
a re-checked handle and never by pattern, clean proven by what is running, and
explicit consent with a cap below the core count on a live development machine;
and the load gate a preflight waits at: as many whole runs at once as the
person's own `load.preflights` in `~/.abcd.noindex/config.json` allows (one by
default, four at most, never a repository's), a test of a few named
packages on its own limit, giving an overdue whole run five minutes at most, race stages kept apart among
checkouts with the race gate (one at a time per account, or `load.race_runs`,
and across accounts all but a narrow window), and no test stage started under memory
pressure at or above the person's own floor.
`SHELL` is generated from the hazard registry `abcd guard` enforces, and recalls on
the commands it names (`rm`, `git push`, `pkill`, …) and on shell work. Ahead of time
it sends a line about the guard and the rules that only warn; what the guard refuses,
an unprovable delete included, reaches the agent at the refusal, and `abcd rules
SHELL` lists every rule. With the guard off, it sends what fits.
`GRILL` carries the asking rules every abcd interview follows (one thing at a
time, the thing being decided quoted in full before the question, options that
widen rather than recommend); it is generated from the same limits the question
check in `abcd guard hook` enforces, and recalls on words of asking and
choosing, so it lands in most sessions. A repository that does not want it
silences it with `{"GRILL": {"state": "dormant"}}` in `.abcd/rules.json`.
`SCRATCH` says where a session's working files go: what is rerun or read later
goes in the main checkout's `.abcd/.work.local/scratch/` (or `logs/`) or under
`~/.abcd.noindex/`, never in a linked worktree's local tier, which `git
worktree remove` deletes; a commit message stays in its worktree's tier. A test
copy, or other file an agent reads back, goes in a directory it makes under
`~/.abcd.noindex/`, keyed on the root-commit SHA (`mktemp -d`, or a mkdir that
fails if the name exists), never a shared conventional name, removed by its exact
path, and never in the host's shared scratchpad, not even for one turn. Its
second rule sends an agent to abcd's commands before it writes a helper script.

### Reset triggers

`SessionStart` and `PreCompact` clear the per-session dedup ledger, so a matched
domain re-injects on the next prompt (the event-driven refresh that recovers
after compaction). Within a session a domain still in force whose rules were sent is not
re-injected unchanged, short of the backstop; one that leaves the active set (deleted, renamed, made
dormant, or a `*<DOMAIN>` activation the next prompt does not repeat) is
injected again when it returns.

For internals see `.abcd/development/brief/05-internals/03-configuration.md`.

<!-- END ABCD -->

# Testimony

Testimony captures usability evidence, on the record.

## Current state

Testimony is a standard-library Go CLI. The `cmd/testimony` entry point
dispatches through `internal/cli`. `testimony open` serves the local browser
library and `testimony sample` creates a narrated offline session. In a
terminal, bare `testimony` offers a start view or the current folder's
`status`. Use `testimony --help` for the command list.

`record` and `record clicks` capture evidence. `transcribe`, `import`,
`merge`, and `report` prepare a session for review. `analyze`, `draft tests`,
and `map code` produce and ingest requests. `review findings`, `review tests`,
and `review refs` record human decisions. `-guided` previews each decision.
Speech recognition runs locally. Analysis, test drafting and source mapping
use requests answered by a separate host. The user-facing documentation is
[`docs/README.md`](docs/README.md). The exact command and file contracts are
[`docs/reference/cli.md`](docs/reference/cli.md) and
[`docs/reference/session-directory.md`](docs/reference/session-directory.md).

Orientation lives in [`.abcd/work/CONTEXT.md`](.abcd/work/CONTEXT.md).

## Build, test, and checks

Run from the repo root. Requires Go (version per `go.mod`).

```bash
make preflight                          # all of CI's checks but zizmor, before a push
go build -o testimony ./cmd/testimony   # build the CLI
gofmt -l .                              # format gate: any output needs gofmt -w
go vet ./...                            # static checks
go test ./...                           # unit tests
go test -race ./...                     # race-enabled
go test -run TestEventsNearWindow ./internal/timeline/   # a single test
./testimony draft tests -render -session examples/sample-session   # needs no timeline
./testimony merge  -session examples/sample-session   # pipeline smoke:
./testimony report -session examples/sample-session   #   writes timeline.jsonl + report.md
./testimony draft tests -session examples/sample-session   # emit the drafting request (after merge)
./testimony map code -render -session examples/sample-session   # issue drafts from the bundled refs.jsonl (after merge)
./testimony map code -session examples/sample-session -repo internal/coderefs/testdata/repo   # emit the mapping request (after merge)
S=$(mktemp -d) && cp examples/sample-session/manifest.json "$S" \
  && ./testimony import -session "$S" -cast internal/cast/testdata/v2.cast   # terminal hand-off smoke
sh -n install.sh && bash -n install.sh  # installer syntax
```

CI (`.github/workflows/ci.yml`) runs every gate above (the single-test example
line is illustrative, not a gate; the race-enabled test line supersedes the
plain one, so CI runs only that one) on every push and pull request, plus
checks with no local command above: installer flag-handling
tests (`--help`/`--dir`/`--version`/`--bogus`), a compile-only cross-check for
the other release platforms, a version-stamp ldflags check, a full-history
`gitleaks` secret scan, and a `zizmor` workflow-security audit.

`make preflight` reads its steps from the `check` job in that workflow, so add a
check there and nowhere else. It needs `gitleaks`. On a clean tree a pass leaves
a receipt for the commit, which `abcd land` needs before it pushes.

<!-- working-conventions 2026-07-17 -->

## Working conventions

- **Three-tier working state.** `.abcd/development/` — durable record,
  committed: dated plans, research notes, and ADRs (MADR format, sequential
  `NNNN`, under `decisions/adrs/`). `.abcd/work/` — shared working state,
  committed: `CONTEXT.md` (current orientation) and `DECISIONS.md`
  (append-only, one-line decision log). `.abcd/.work.local/` — local
  ephemeral, gitignored: `NEXT.md` handover, `scratch/`, `logs/` — runtime
  artefacts go here, never in tracked directories.
- **Decisions.** One dated line in `.abcd/work/DECISIONS.md`; promote
  architecture-shaping decisions to ADRs.
- **Docs.** `docs/` is user-facing only, one Diátaxis type per page, present
  tense only. British English in prose; US English in code and commits. No
  stray root markdown beyond the standard set.
- **Privacy.** No absolute local paths, hostnames, usernames, emails,
  tokens, or private repository names in anything committed; repo-relative
  paths only. Commits use the identity each contributor
  records on their own machine under `~/.abcd.noindex/` (repo-local git
  config matches it); the repository names no one.
- **Personas.** Examples and user stories use Alice, Bob, and Carol — never
  other names.
- Refer to the maintainer as they/them in every artefact.
- **Git.** Never commit or push without being asked; substantive work goes
  on a branch and PR. New dependencies need explicit sign-off first.

<!-- /working-conventions -->

## Attribution

AI-assisted commits carry an `Assisted-by:` trailer, kernel format
(e.g. `Assisted-by: Claude:claude-fable-5`) — disclosure, not authorship.
Never `Co-Authored-By:` for AI: it asserts an authorship the tool does not
hold. The human is the author of record, responsible for all AI-assisted
output.
