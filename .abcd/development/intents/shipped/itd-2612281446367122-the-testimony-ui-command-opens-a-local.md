---
id: itd-2612281446367122
slug: the-testimony-ui-command-opens-a-local
spec_id: spc-2612281448061205
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2612281443293716, itd-10]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
related_issues: [iss-2612281457541927, iss-2612281457554801, iss-2612281530444223]
---

# Open a local session library from the same executable

## Press Release

> The `testimony ui` command opens a local library in a browser on the same computer. Alice can find an existing session or open a working sample immediately. “I can show the report without explaining the folder layout,” says Alice.

## Why This Matters

Reviewing a recording should not require knowing which command produced each file or operating a separate service.

## Mechanism

Serve the embedded interface from the command and use the same manifests, sessions and merger. A session opened interchangeably from the browser and shell tests that design.

## Scope Conditions

- The browser and Testimony process share one computer and a local library. A recogniser is optional. The server runs until the operator stops it. <!-- cond: cond-2612281448067656 -->

## Acceptance Criteria

- **Given** a library root and a browser, **when** Alice runs `testimony ui -no-open -out DIR`, **then** the command prints the local address and serves the interface without starting the browser.
- **Given** no recording helpers or network connection, **when** Alice creates a sample from the library, **then** the session opens with a timeline, findings and an exportable report.
- **Given** a completed command-line capture with no timeline, **when** Alice opens it in the library, **then** they can build the timeline after capture ends and competing work is refused while it is active.
- **Given** a temporarily unreadable library, **when** Alice restores access and retries, **then** the interface recovers without starting another server.

## Planning basis

This is a retrospective plan for the local work based on `d48237e`. Its criteria describe observable outcomes. The comparison records the evidence and its limits separately.

## Decisions

Keep this intent separate from itd-2612281443293716. A sample can stand alone at the command line. The library also opens sessions created elsewhere.

## Audit Notes

The fidelity review follows comparison with the working tree.

<!-- abcd-review: INGESTED receipt=rcp-a64737361d35 -->
Fidelity review — receipt rcp-a64737361d35 (verifier intent-auditor gpt-6).

Provenance: intent-auditor@gpt-6 · rubric_hash sha256:b81f033fe3ed82e2df7be84d53db417ca891ebc280b11f85a53501dfdc4007c2 · prompt_hash sha256:924da45cb31f84120e7071fa46067c6b40a5c526f97616562a1716ea3a534be4
Input attestations: diff:d48237e to local worktree, binary git diffs per cited path in sorted order including untracked files@sha256:97cf5222edea773335936c3ae15ab11feb4a526f8b154e39c736b4735f72379f; snapshot:Local working files cited in this review, each once in sorted path order@sha256:1da6c4067f516847e2094a81f759a65875b9f4673db6cd8b877d329348bc1664;

Acceptance rollup: MET 4 · MET_WITH_CONCERNS 0 · NOT_MET 0 · INCONCLUSIVE 0

Per-criterion verdicts:
- ac-1 — MET: The command prints the address and chosen directory before checking the opener flag. The launch test visits both endpoints and checks that the substitute opener stays idle.
  evidence: internal/webui/server.go:52 — "if !opts.NoOpen {"
  evidence: cmd/testimony/ui_test.go:106 — "browser started with -no-open"
- ac-2 — MET: The browser calls the shared sample creator. With the tool path empty, the test opens 20 entries and five findings and compares the download with the saved report.
  evidence: internal/webui/library.go:62 — "sample.Create(l.opts.Root)"
  evidence: .abcd/development/research/2026-12-28-local-interface-checks.md:15 — "opens 20 entries and checks the five findings and report."
- ac-3 — MET: Building the timeline uses the first-merge operation. The capture test observes a conflict while locked and a single event at 1.5 seconds after release.
  evidence: internal/webui/analysis.go:20 — "timeline.MergeNew(dir)"
  evidence: internal/webui/analysis_test.go:40 — "data.Timeline[0].T != 1.5"
- ac-4 — MET: Try again requests the library from the same server. The narrow browser fixture returns one read error and then opens a sample.
  evidence: internal/webui/assets/app.js:140 — "() => reload(idFromHash())"
  evidence: internal/webui/testdata/browser/browser_test.go:95 — "if libraryUnavailable.Swap(false)"

Gap audit:
- honoured:
  - The library opens ordinary session directories through their manifests and leaves recording behind an explicit action.
    evidence: internal/webui/library.go:45 — "session.LoadManifest(filepath.Join(l.opts.Root, d.Name()))"
    evidence: cmd/testimony/ui_test.go:108 — "len(files) > 0"
  - The narrow and desktop browser checks filter sessions by participant and open a result without resetting the selected library.
    evidence: internal/webui/testdata/browser/checks.js:156 — "searchLibrary('p1', [id, sampleID])"
    evidence: internal/webui/testdata/browser/checks.js:161 — "opening a session from filtered results"
- diverged: (none)
- missing: (none)

Scope-condition dispositions:
- cond-2612281448067656 — survived: The command serves embedded assets on the same computer until interrupted. Opening a library or sample needs no recogniser.
  evidence: internal/webui/server.go:40 — "signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)"
  evidence: internal/webui/server.go:84 — "//go:embed assets/*"
<!-- abcd-review-end receipt=rcp-a64737361d35 -->

## Grounds

- pursued: A command-line session should reopen in a browser without copying it. Needing an account, model or second session store would refute this.
