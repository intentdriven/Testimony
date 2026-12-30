---
id: itd-2612281445307644
slug: alice-can-import-a-long-session-open-its
spec_id: spc-2612281448064313
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2, itd-9, itd-3, itd-11]
severity: minor
impact: fix
origin: researcher-authored
production_mode: hand-written
related_issues: [iss-2612281452130916, iss-2612281452136232, iss-2612281452141755, iss-2612281452142029, iss-2612281452152133, iss-2612281452156023, iss-2612281452153690, iss-2612281452166624, iss-2612281452162116, iss-2612281452168396, iss-2612281452179794, iss-2612281452177689, iss-2612281452170213, iss-2612281452188102, iss-2612281452182660, iss-2612281452182420, iss-2612281452198600, iss-2612281452199767, iss-2612281452202182, iss-2612281452204231, iss-2612281452201684, iss-2612281452215278, iss-2612281452217913, iss-2612281452218201, iss-2612281452227523, iss-2612281452221637, iss-2612281452231527, iss-2612281452239415, iss-2612281452239732, iss-2612281452249653, iss-2612281452247795, iss-2612281452255504, iss-2612281452251026, iss-2612281452257478, iss-2612281452261052, iss-2612281452268825, iss-2612281456510176, iss-2612281456516449, iss-2612281512595509, iss-2612281513005852, iss-2612281513010137, iss-2612281513015494, iss-2612281513020385, iss-2612281513022115, iss-2612281513020444]
---

# Work through long recordings without repeatedly scanning the session

## Press Release

> Alice can import a long session, open its report and prepare follow-up work on many findings. “The next test case no longer means reading the whole recording again,” says Alice.

## Why This Matters

Repeated scans and copying grow costly when a long recording supports hundreds of nearby findings. A fast result is useful only when it retains the same evidence.

## Mechanism

Use ordered streams and shared event windows, bound working buffers and avoid repeated encoding. Differential output and paired workload measurements can falsify either the fidelity or efficiency claim.

## Scope Conditions

- Measurements apply to documented synthetic workloads and local toolchains. Unordered and exchanged inputs remain supported. The measurements describe these fixtures only. <!-- cond: cond-2612281448066465 -->

## Acceptance Criteria

- **Given** sorted and unsorted evidence with ties, **when** Alice merges and renders it, **then** the ordering, duplicate handling and event ownership match the documented semantics.
- **Given** many confirmed findings with overlapping windows, **when** Alice drafts tests or maps code, **then** the correct events appear without a full independent timeline scan per finding.
- **Given** large transcripts, repeated decisions and long source files, **when** the same fixtures run through the revised commands, **then** representative elapsed time, bytes or allocation counts improve with checks for equivalent output.

## Planning basis

This is a retrospective plan for the local work based on `d48237e`. Its criteria describe observable outcomes. The comparison records the evidence and its limits separately.

## Decisions

Keep this intent separate from itd-2. The same outputs must be usable for large sessions. Timing and allocation comparisons test an independent claim.

## Audit Notes

The fidelity review follows comparison with the working tree.

<!-- abcd-review: INGESTED receipt=rcp-2f5274b8f9e1 -->
Fidelity review — receipt rcp-2f5274b8f9e1 (verifier intent-auditor gpt-6).

Provenance: intent-auditor@gpt-6 · rubric_hash sha256:b81f033fe3ed82e2df7be84d53db417ca891ebc280b11f85a53501dfdc4007c2 · prompt_hash sha256:eedea5db9bb8409dce9307c6ba674c6cdfee87e65b193588716e1ca63e186af4
Input attestations: diff:d48237e to local worktree, binary git diffs per cited path in sorted order including untracked files@sha256:e3a4d0b2b75ce75fd7269de2a460b89b2a949a2023738f4f4eae8e5d3525a8ec; snapshot:Local working files cited in this review, each once in sorted path order@sha256:ccfe260c72b6f6fa923a7e6d79dd446982b32e2062515bc06505e14cb680562f;

Acceptance rollup: MET 3 · MET_WITH_CONCERNS 0 · NOT_MET 0 · INCONCLUSIVE 0

Per-criterion verdicts:
- ac-1 — MET: Ordered and shuffled streams keep speech first on ties and preserve the original order within each stream. The report checks repeated identifiers by position and attaches each event to its first matching utterance.
  evidence: internal/timeline/performance_test.go:110 — "func TestBuildEntriesInterleavesStableTies("
  evidence: internal/report/report_test.go:1136 — "func TestRenderOverlappingWindows("
- ac-2 — MET: A single pass indexes the cited evidence. Two binary searches select each window. The fixtures compare expected event identifiers, including simultaneous events shared by two findings.
  evidence: internal/drafttests/window.go:78 — "lo := sort.Search(len(entries)"
  evidence: internal/drafttests/drafttests_test.go:216 — ""ev-002,ev-003", "utt-001,ev-002,ev-003""
- ac-3 — MET: The recorded median for 60,000 report entries falls from 75.405 to 67.191 ms. The comparison covers 576 report layouts and 82 merge fixtures. These figures come from the paired local trials.
  evidence: .abcd/development/research/2026-12-27-first-run-review.md:58 — "60,000 timeline entries | 75.405 | 67.191"
  evidence: .abcd/development/research/2026-12-27-first-run-review.md:106 — "576 report layouts (2,451,498 identical"

Gap audit:
- honoured:
  - Drafting and mapping both use the shared window lookup and reuse rendered entries across overlapping windows.
    evidence: internal/drafttests/emit.go:163 — "WindowWriter(&b, Windows(entries, confirmed, window))"
    evidence: internal/coderefs/emit.go:146 — "drafttests.WindowWriter(&b, drafttests.Windows(entries, mappable, window))"
  - The measured allocations for reading 750 drafts and decisions fall from 1,720,544 to 1,222,785 bytes. A five-line preview of a 1 MB source file falls from 4,005,632 to 10,024 bytes.
    evidence: .abcd/development/research/2026-12-27-first-run-review.md:86 — "1,720,544 → 1,222,785 B"
    evidence: .abcd/development/research/2026-12-27-performance-review.md:76 — "4,005,632 → 10,024 B"
  - The comparison retains the slower version command and identifies one changed line in the drafting instructions about the default capture mode.
    evidence: .abcd/development/research/2026-12-27-first-run-review.md:60 — "4.780 | 5.165"
    evidence: .abcd/development/research/2026-12-27-first-run-review.md:52 — "differs on one line describing the capture mode default."
  - The performance review checks output equivalence and the preview tests retain the line numbering used at ingest.
    evidence: .abcd/development/research/2026-12-27-performance-review.md:13 — "produces identical Markdown, JSONL and drafting output."
    evidence: internal/coderefs/review_test.go:204 — "func TestSnippetUsesIngestLineCount("
- diverged: (none)
- missing: (none)

Scope-condition dispositions:
- cond-2612281448066465 — survived: The measurements are specific to the documented synthetic workloads and local toolchains. The regression fixtures exercise shuffled inputs as well as already ordered streams.
  evidence: .abcd/development/research/2026-12-27-first-run-review.md:49 — "median elapsed milliseconds on macOS arm64 with Go 1.26.10."
  evidence: internal/timeline/performance_test.go:126 — "events[0], events[3] = events[3], events[0]"
<!-- abcd-review-end receipt=rcp-2f5274b8f9e1 -->

## Grounds

- pursued: A session with many findings should avoid a new full scan for each finding. An unchanged growth curve or changed report bytes would disprove the proposed improvement.
