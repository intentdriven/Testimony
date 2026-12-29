---
review_of_commit: d48237e9cf441145a73afe8bdf85499fd072967e
dirty: true
---
# Consistency review — the brief and every intent

- date: 2026-12-28
- scope: the whole corpus — the brief and every intent outside `superseded/`, each against the rest
- read: commit `d48237e9cf441145a73afe8bdf85499fd072967e`, corpus sha256:de786298ec6f59f4b346bf73137b6e30e306518a1721636c5befea2cc8a8bd1d over 48 documents
- dirty: the corpus was read from a working tree holding 27 uncommitted corpus path(s), so an end quoted from one of them may not be at that commit: `.abcd/development/brief/02-constraints/01-platform.md`, `.abcd/development/brief/04-surfaces/07-review.md`, `.abcd/development/brief/06-delivery/02-verification.md`, `.abcd/development/intents/drafts/itd-2609152113364815-testimony-maps-a-confirmed-terminal-session-finding-to-the-c.md`, `.abcd/development/intents/drafts/itd-4-reference-capture.md`, `.abcd/development/intents/drafts/itd-5-participant-ready.md`, `.abcd/development/intents/drafts/itd-7-native-app-capture.md`, `.abcd/development/intents/planned/itd-2609152113364815-testimony-maps-a-confirmed-terminal-session-finding-to-the-c.md`, `.abcd/development/intents/planned/itd-2612281443293716-alice-runs-testimony-sample-on-a-machine.md`, `.abcd/development/intents/planned/itd-2612281445248811-installing-testimony-gives-alice-a.md`, `.abcd/development/intents/planned/itd-2612281445272390-command-help-gives-alice-a-short-way-to.md`, `.abcd/development/intents/planned/itd-2612281445280803-alice-retries-transcription-or-imports-a.md`, `.abcd/development/intents/planned/itd-2612281445280911-alice-records-microphone-audio-or-tries.md`, `.abcd/development/intents/planned/itd-2612281445293471-speech-clicks-and-terminal-output-follow.md`, `.abcd/development/intents/planned/itd-2612281445295177-reviewers-can-replace-an-unchecked.md`, `.abcd/development/intents/planned/itd-2612281445307644-alice-can-import-a-long-session-open-its.md`, `.abcd/development/intents/planned/itd-2612281446367122-the-testimony-ui-command-opens-a-local.md`, `.abcd/development/intents/planned/itd-2612281446377500-alice-records-narration-in-the-browser.md`, `.abcd/development/intents/planned/itd-2612281446379226-alice-selects-an-installed-speech-engine.md`, `.abcd/development/intents/planned/itd-2612281446379396-in-the-browser-alice-selects-a-finding.md`, `.abcd/development/intents/planned/itd-2612281446385526-a-compact-session-summary-shows-alice.md`, `.abcd/development/intents/planned/itd-3-codebase-mapping.md`, `.abcd/development/intents/planned/itd-4-reference-capture.md`, `.abcd/development/intents/planned/itd-5-participant-ready.md`, `.abcd/development/intents/planned/itd-7-native-app-capture.md`, `.abcd/development/intents/shipped/itd-1-record-command.md`, `.abcd/development/intents/shipped/itd-2-analysis-findings.md`
- receipt: rcp-78cfe12cb81c
- payload: sha256:285bd49c7fa55d3dfad3aa92d0da67daa936c99922705bbf4d3f7a97589525ad
- verifier: intent-auditor gpt-6
- findings: 7 (terminology drift 0 · premise contradiction 5 · scope leakage 0 · sequencing impossibility 2 · naming conflict 0)

Produced by `abcd intent consistency`: the binary assembled the corpus and validated
the findings against it, and the judgement rode the host. Each finding is filed in
the issue ledger with this report as its evidence, linked to the open record that
already held it, or marked addressed when a resolved or won't-fix record carries its
key. The brief and the intents were not edited.

## Findings

| # | Class | Severity | Key | End A | End B | Ledger |
|---|---|---|---|---|---|---|
| 1 | sequencing impossibility | major | `cfk-c992717ed895f773` | `.abcd/development/brief/04-surfaces/07-review.md:95` | `.abcd/development/brief/04-surfaces/08-draft-tests.md:132` | iss-2612281530447362 (filed) |
| 2 | premise contradiction | minor | `cfk-9e94cc36d08419dc` | `.abcd/development/brief/01-product/02-scope.md:45` | `.abcd/development/brief/02-constraints/01-platform.md:6` | iss-2612281530444223 (filed) |
| 3 | premise contradiction | minor | `cfk-f5e20a9e9a1f0354` | `.abcd/development/brief/04-surfaces/04-report.md:13` | `.abcd/development/intents/shipped/itd-12-session-dir-inference.md:30` | iss-2612281530448117 (filed) |
| 4 | premise contradiction | minor | `cfk-5bd3d634b6f01959` | `.abcd/development/brief/06-delivery/01-phases.md:8` | `.abcd/development/intents/shipped/itd-3-codebase-mapping.md:29` | iss-2612281530454934 (filed) |
| 5 | sequencing impossibility | minor | `cfk-3c7e443043c858e0` | `.abcd/development/intents/shipped/itd-11-terminal-cast-import.md:49` | `.abcd/development/intents/shipped/itd-3-codebase-mapping.md:37` | iss-2612281530455484 (filed) |
| 6 | premise contradiction | minor | `cfk-61e989e038aa1b0c` | `.abcd/development/intents/shipped/itd-11-terminal-cast-import.md:40` | `.abcd/development/brief/04-surfaces/06-analyze.md:4` | iss-2612281530456266 (filed) |
| 7 | premise contradiction | minor | `cfk-b33373bb5b0b43c8` | `.abcd/development/brief/05-internals/01-packages.md:7` | `.abcd/development/brief/06-delivery/02-verification.md:76` | iss-2612281530453902 (filed) |

### 1. Rejecting a mislinked test blocks the prescribed replacement.

- class: sequencing impossibility · severity: major · finding_ref: cfk-c992717ed895f773 · ledger: iss-2612281530447362 (filed)
- end A: `.abcd/development/brief/04-surfaces/07-review.md:95` — “way to change the link is to reject the draft and ingest a new one.”
- end B: `.abcd/development/brief/04-surfaces/08-draft-tests.md:132` — “ingest refuses to overwrite a `tests.jsonl` that already holds decision records.”

Rejection appends a decision. The next ingest then refuses to replace tests.jsonl, so the reviewer cannot follow the correction instructions in that session. State this limit in the review and schema pages and describe only a recovery route that preserves the decision history.

### 2. The brief rules out a Linux browser interface that the platform page includes.

- class: premise contradiction · severity: minor · finding_ref: cfk-9e94cc36d08419dc · ledger: iss-2612281530444223 (filed)
- end A: `.abcd/development/brief/01-product/02-scope.md:45` — “Linux stays CLI-only either way.”
- end B: `.abcd/development/brief/02-constraints/01-platform.md:6` — “**macOS and Linux** both build the same CLI with its embedded `ui` command. Browser recording depends on microphone access and AudioWorklet.”

Someone choosing a capture method on Linux gets different answers. Distinguish the embedded browser interface on both platforms from managed microphone and screen capture through record on macOS. Carry that distinction into the brief index and phase table.

### 3. The command tables require a session flag even inside a session.

- class: premise contradiction · severity: minor · finding_ref: cfk-f5e20a9e9a1f0354 · ledger: iss-2612281530448117 (filed)
- end A: `.abcd/development/brief/04-surfaces/04-report.md:13` — “| `-session` | (required) | session directory |”
- end B: `.abcd/development/intents/shipped/itd-12-session-dir-inference.md:30` — “When `-session` is omitted, each command checks whether the current working directory itself looks like a session directory (holds a `manifest.json`) and uses it if so.”

The shipped inference rule lets Alice run report from a directory containing manifest.json. Update the flag tables for report, merge, transcribe and analyze to show when the flag is optional and that an explicit directory wins.

### 4. The phase table says codebase mapping has yet to start.

- class: premise contradiction · severity: minor · finding_ref: cfk-5bd3d634b6f01959 · ledger: iss-2612281530454934 (filed)
- end A: `.abcd/development/brief/06-delivery/01-phases.md:8` — “Convention adopted in the demo app; mapping not started”
- end B: `.abcd/development/intents/shipped/itd-3-codebase-mapping.md:29` — “Ingesting the answer into a new record family, `refs.jsonl`, beside `findings.jsonl` and `tests.jsonl`”

The shipped workflow already maps confirmed findings with a selector or route. Align the phase table, product overview and session schema with the refs.jsonl proposals and human decisions. Keep terminal mapping separate.

### 5. Terminal import points to a mapping step that excludes terminal anchors.

- class: sequencing impossibility · severity: minor · finding_ref: cfk-3c7e443043c858e0 · ledger: iss-2612281530455484 (filed)
- end A: `.abcd/development/intents/shipped/itd-11-terminal-cast-import.md:49` — “Resolving cast-stream anchors to source locations; that is the codebase-mapping step (itd-3)”
- end B: `.abcd/development/intents/shipped/itd-3-codebase-mapping.md:37` — “Anchoring a finding from a terminal session on the command or output text in the timeline; a terminal finding carries no selector or route, and the timeline text keeps its escape sequences, so that is its own draft (itd-2609152113364815).”

The shipped mapper requires a selector or route. Point the import hand-off to the separate terminal mapping intent, itd-2609152113364815, so readers know which step can resolve command output.

### 6. The terminal guidance says analyze sends the timeline to a model.

- class: premise contradiction · severity: minor · finding_ref: cfk-61e989e038aa1b0c · ledger: iss-2612281530456266 (filed)
- end A: `.abcd/development/intents/shipped/itd-11-terminal-cast-import.md:40` — “`analyze` sends timeline text to a model”
- end B: `.abcd/development/brief/04-surfaces/06-analyze.md:4` — “the CLI never calls a model, holds no keys, and adds no network dependency.”

The command emits a request. The operator decides whether and where to run it. Keep the advice to inspect or redact terminal output and identify handing the request to a host as the point when data may leave the machine.

### 7. The CLI inventory omits the browser command used by the verification guide.

- class: premise contradiction · severity: minor · finding_ref: cfk-b33373bb5b0b43c8 · ledger: iss-2612281530453902 (filed)
- end A: `.abcd/development/brief/05-internals/01-packages.md:7` — “`flag.FlagSet` per subcommand (`demo`, `record`, `transcribe`, `import`, `merge`, `report`, `analyze`, `draft-tests`, `review`, `version`, `help`)”
- end B: `.abcd/development/brief/06-delivery/02-verification.md:76` — “For a live check, run `go run ./cmd/testimony ui -out "$library" -model "$model"`”

The verification guide runs ui through the same entry point. Reconcile the package map and command index with the available commands. The package list also omits map, and the index leaves out the draft-tests page.
