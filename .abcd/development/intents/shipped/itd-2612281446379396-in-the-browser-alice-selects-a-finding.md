---
id: itd-2612281446379396
slug: in-the-browser-alice-selects-a-finding
spec_id: spc-2612281448080445
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2612281446367122, itd-2612281445295177, itd-2]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
related_issues: [iss-2612281457572752, iss-2612281457580092, iss-2612281457584887, iss-2612281457597830, iss-2612281457595901, iss-2612281457592585]
---

# Review a finding alongside its quote and export the report

## Press Release

> In the browser Alice selects a finding, checks the cited words and nearby events, and records a verdict. They can export the report immediately. “I can see why the participant said it and what I decided,” says Alice.

## Why This Matters

A timestamp alone can point at the wrong line. The cited quote and the latest review must remain connected through paging, filtering and edits from another tab.

## Mechanism

Use the timeline IDs, current findings revision and existing append path. Comparing an exported report with a fresh CLI report checks that both interfaces interpret the decision identically.

## Scope Conditions

- Findings come from a separately answered text request. The browser reviews findings only. Test drafts, references and explicit backend declarations remain available through the CLI. <!-- cond: cond-2612281448087302 -->

## Acceptance Criteria

- **Given** a transcript and a returned analysis answer, **when** Alice downloads the request and imports the answer, **then** the validated findings start unverified and invalid evidence is refused.
- **Given** a quote across a page boundary or at a shared timestamp, **when** Alice selects and searches the evidence, **then** the cited line remains reachable and playback seeks to the requested time where audio exists.
- **Given** two tabs displaying one finding, **when** Alice saves a verdict in one and attempts a stale change in the other, **then** only the current decision is accepted and the other tab can refresh.
- **Given** a reviewed session, **when** Alice downloads a fresh report, **then** the Markdown matches the CLI rendering for the same evidence.

## Planning basis

This is a retrospective plan for the local work based on `d48237e`. Its criteria describe observable outcomes. The comparison records the evidence and its limits separately.

## Decisions

Keep this intent separate from itd-2612281446367122. A library entry does not establish that a cited quote or updated verdict reaches the report.

## Audit Notes

The fidelity review follows comparison with the working tree.

<!-- abcd-review: INGESTED receipt=rcp-7799ed35be49 -->
Fidelity review — receipt rcp-7799ed35be49 (verifier intent-auditor gpt-6).

Provenance: intent-auditor@gpt-6 · rubric_hash sha256:b81f033fe3ed82e2df7be84d53db417ca891ebc280b11f85a53501dfdc4007c2 · prompt_hash sha256:ea224d6211c16fd47d6653ab3062897ef4ee3045df724dae59e61a9c3e67d719
Input attestations: diff:d48237e to local worktree, binary git diffs per cited path in sorted order including untracked files@sha256:2762779ab007ebd33adb761f936f06880b1e9f1dfcfdd3215d97fc160fd09bfc; snapshot:Local working files cited in this review, each once in sorted path order@sha256:686c64fb3853643c4c623fd4ee8ff655e430e9b6162a034c78b01f32a185e04b;

Acceptance rollup: MET 3 · MET_WITH_CONCERNS 1 · NOT_MET 0 · INCONCLUSIVE 0

Per-criterion verdicts:
- ac-1 — MET_WITH_CONCERNS: The round trip downloads the request, rejects an invented quotation and imports a valid finding as unverified. An empty answer remains a manual review case because ingest requires a finding.
  evidence: internal/webui/analysis_test.go:57 — "path+"/findings", invalid)"
  evidence: internal/webui/analysis_test.go:64 — "data.Findings[0].Status != "unverified""
- ac-2 — MET: Selecting a finding clears filters and seeks by the cited speech ID and quotation. The browser checks pagination, tied rows and delayed metadata. Searches on a large timeline also reach the selected event.
  evidence: internal/webui/assets/timeline.js:300 — "seek(rows[index].t, index)"
  evidence: internal/webui/testdata/browser/checks.js:265 — "get('entry-utt-100')?.classList.contains('current') && +get('seek').value === 99"
- ac-3 — MET: The same server serialises verdicts and compares each revision before appending. A second tab with an old revision receives a conflict and can refresh to read the saved result.
  evidence: internal/webui/library.go:223 — "decision.Revision != revision(fs, vs)"
  evidence: internal/webui/server_test.go:124 — "checkDelayedResponse(t, h, path+"/review", body, path+"/review", 409)"
- ac-4 — MET: Export renders the current session on demand with the default window. The local comparison records byte equality with the CLI for a reviewed sample and a speech trial.
  evidence: internal/webui/library.go:190 — "report.Render(dir, report.DefaultWindow)"
  evidence: .abcd/development/research/2026-12-28-local-interface-checks.md:34 — "The browser export matches the CLI report byte for byte on this trial"

Gap audit:
- honoured:
  - The request reserves empty lists for human review. The shared importer requires at least one finding.
    evidence: internal/analyze/emit.go:150 — "return an empty list for the human reviewer. Ingest requires at least one finding."
    evidence: internal/analyze/ingest.go:126 — "if len(raws) == 0 {"
  - The review uses the stored verdict history and the playback controls keep the requested media time inside the clip.
    evidence: internal/webui/library.go:226 — "review.RecordVerdict(review.Options{Dir: dir"
    evidence: internal/webui/assets/timeline.js:216 — "at < audio.duration && at !== audio.currentTime"
- diverged: (none)
- missing: (none)

Scope-condition dispositions:
- cond-2612281448087302 — survived: The browser imports a separately answered request with no backend declaration and reviews findings. The CLI also accepts test and code reference decisions and explicit provenance.
  evidence: internal/webui/analysis.go:41 — "analyze.NewProvenance("", "", time.Now().Format(time.DateOnly))"
  evidence: internal/cli/cli.go:77 — "[-kind findings|tests|refs]"
<!-- abcd-review-end receipt=rcp-7799ed35be49 -->

## Grounds

- pursued: A reviewer should reach the cited words and the same recorded verdict in both interfaces. A stale write or mismatched report would refute this.
