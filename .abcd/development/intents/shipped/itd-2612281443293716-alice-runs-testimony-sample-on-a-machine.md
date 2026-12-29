---
id: itd-2612281443293716
slug: alice-runs-testimony-sample-on-a-machine
spec_id: spc-2612281447591798
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2, itd-9, itd-3, itd-10]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
related_issues: [iss-2612281456362451, iss-2612281456374343]
---

# Try a complete session offline with one command

## Press Release

> Alice runs `testimony sample` on a machine with no speech tools or network access. A fresh session contains synthetic evidence, a report and reviewable findings. “I can see a whole study and try a decision before I record anyone,” says Alice.

## Why This Matters

A first trial should answer what the report and a real review look like before anyone grants microphone access or installs a recogniser.

## Mechanism

Bundling the six source files and running the actual merger and reporter makes the first session representative. An example that only works inside the checkout would disprove that.

## Scope Conditions

- A local executable and a writable output directory are available. Sample events, speech and decisions are synthetic. The example includes no audio. <!-- cond: cond-2612281447592237 -->

## Acceptance Criteria

- **Given** an empty working directory and no tools on the search path, **when** Alice runs `testimony sample -out DIR`, **then** a fresh session contains a manifest, transcript, interactions, findings, draft tests, references, timeline and report.
- **Given** the new session, **when** Alice opens the report and renders its accepted test cases, **then** the report contains ten utterances and ten events and the plan includes T-001 and T-002.
- **Given** a reviewed sample, **when** Alice runs the command again, even alongside another invocation, **then** each run has its own session identity and preserves the earlier review.

## Planning basis

This is a retrospective plan for the local work based on `d48237e`. Its criteria describe observable outcomes. The comparison records the evidence and its limits separately.

## Decisions

Keep this intent separate from itd-2. A first run produces synthetic evidence without any capture or model step. The analysis workflow consumes real evidence.

## Audit Notes

The fidelity review follows comparison with the working tree.

<!-- abcd-review: INGESTED receipt=rcp-b0d6468f9123 -->
Fidelity review — receipt rcp-b0d6468f9123 (verifier intent-auditor gpt-6).

Provenance: intent-auditor@gpt-6 · rubric_hash sha256:b81f033fe3ed82e2df7be84d53db417ca891ebc280b11f85a53501dfdc4007c2 · prompt_hash sha256:087dafe6dfae7fda8050e9553429f37e553112331ddb3463cb0eac63b6e41845
Input attestations: diff:d48237e to local worktree, binary git diffs per cited path in sorted order including untracked files@sha256:f4a6124508c608eaeff66300102b4deb5d9c1bf143bf7acbf6bb775c6d15d306; snapshot:Local working files cited in this review, each once in sorted path order@sha256:ad7e23e24cde5f7ebcfb8bd2a8ac7e9cc61da019739f808431bc610692a26ff3;

Acceptance rollup: MET 3 · MET_WITH_CONCERNS 0 · NOT_MET 0 · INCONCLUSIVE 0

Per-criterion verdicts:
- ac-1 — MET: The executable reads its embedded inputs, then builds the timeline and report. The offline trial records all eight files.
  evidence: internal/sample/sample.go:38 — "examples.Sample.ReadDir("sample-session")"
  evidence: .abcd/development/research/2026-12-27-first-run-review.md:104 — "agree on all eight files"
- ac-2 — MET: The first-run trial records ten utterances, ten events and both expected test cases.
  evidence: .abcd/development/research/2026-12-27-first-run-review.md:14 — "The report covers 10 utterances and 10 events."
  evidence: .abcd/development/research/2026-12-27-first-run-review.md:15 — "`T-001` and `T-002`."
- ac-3 — MET: Each run allocates a fresh directory and uses its name as the session identity. Eight concurrent runs left the earlier report intact.
  evidence: internal/sample/sample.go:28 — "os.MkdirTemp(root, "sample-")"
  evidence: .abcd/development/research/2026-12-27-first-run-review.md:20 — "Nine independent directories contain 72 files."

Gap audit:
- honoured:
  - The ordinary merge and report operations generate the example outputs.
    evidence: internal/sample/sample.go:55 — "timeline.Merge(dir)"
    evidence: internal/sample/sample.go:59 — "report.Render(dir, report.DefaultWindow)"
- diverged: (none)
- missing: (none)

Scope-condition dispositions:
- cond-2612281447592237 — survived: The writable directory holds a synthetic study. The six embedded inputs exclude audio.
  evidence: examples/sample.go:9 — "sample-session/manifest.json sample-session/transcript.jsonl sample-session/interactions.jsonl"
  evidence: examples/sample.go:10 — "sample-session/findings.jsonl sample-session/tests.jsonl sample-session/refs.jsonl"
<!-- abcd-review-end receipt=rcp-b0d6468f9123 -->

## Grounds

- pursued: One executable should demonstrate the whole study without setup. Any file read from a checkout or a second run that overwrites a review would disprove this.
