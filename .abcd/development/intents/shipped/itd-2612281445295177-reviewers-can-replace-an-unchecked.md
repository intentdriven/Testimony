---
id: itd-2612281445295177
slug: reviewers-can-replace-an-unchecked
spec_id: spc-2612281448053288
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2, itd-9, itd-3]
severity: minor
impact: fix
origin: researcher-authored
production_mode: hand-written
related_issues: [iss-2612281452279423, iss-2612281452273485, iss-2612281452274350, iss-2612281452287524, iss-2612281452282739, iss-2612281452293379, iss-2612281452296347, iss-2612281456480445, iss-2612281456484361, iss-2612281456480122, iss-2612281456492396, iss-2612281456494857, iss-2612281456499481, iss-2612281530447362]
---

# Keep human decisions intact through retries and corrections

## Press Release

> Reviewers can replace an unchecked answer and correct a decision without erasing prior judgements. Alice sees what was saved even if the terminal stops accepting output. “I know whether to retry or check the record,” says Alice.

## Why This Matters

A reviewer needs to trust that the displayed quote, the decision and any duplicate target still refer to the same evidence.

## Mechanism

Validate the whole proposed change, check the current file and selected identities under lock, then append or replace once. An overlapping writer or failing prompt tests the order.

## Scope Conditions

- Findings, draft tests and code references use the local append-only decision format. Machine proposals are replaceable until a human decision exists. <!-- cond: cond-2612281448051871 -->

## Acceptance Criteria

- **Given** an ambiguous answer, repeated field or invalid edit, **when** Alice submits it, **then** ingest or review refuses the whole change and keeps earlier records.
- **Given** a waiting writer or an open reader, **when** a machine answer is replaced, **then** readers see complete snapshots and waiting writers recheck the current file before saving.
- **Given** a stale finding or duplicate target, **when** a reviewer tries to save, **then** the command refuses the stale decision without appending it.
- **Given** an unreadable prompt or a confirmation that fails after saving, **when** Alice reviews evidence, **then** the former saves nothing and the latter identifies the saved decision.
- **Given** a destination that names session evidence, **when** Alice requests a document export, **then** the command refuses to replace that evidence.

## Planning basis

This is a retrospective plan for the local work based on `d48237e`. Its criteria describe observable outcomes. The comparison records the evidence and its limits separately.

## Decisions

Keep this intent separate from itd-2. The existing workflow describes verification. The additional guarantee concerns interruption, contention and corrupt replacement answers across all three review queues.

## Audit Notes

The fidelity review follows comparison with the working tree.

<!-- abcd-review: INGESTED receipt=rcp-8e4f507f677a -->
Fidelity review — receipt rcp-8e4f507f677a (verifier intent-auditor gpt-6).

Provenance: intent-auditor@gpt-6 · rubric_hash sha256:b81f033fe3ed82e2df7be84d53db417ca891ebc280b11f85a53501dfdc4007c2 · prompt_hash sha256:5be70ed4a1e9139a826ae0d717d3bf8e53c85278a9e6398aa0b9b4de6327b2b3
Input attestations: diff:d48237e to local worktree, binary git diffs per cited path in sorted order including untracked files@sha256:265efcc0c693885d266ea8eeb719d544a1a0ebb0a30955c170542cb21bec92b3; snapshot:Local working files cited in this review, each once in sorted path order@sha256:09d0151ecc4587d51e64939b71323f6971368acb0e807c2ce6d6be7cd46269e1;

Acceptance rollup: MET 5 · MET_WITH_CONCERNS 0 · NOT_MET 0 · INCONCLUSIVE 0

Per-criterion verdicts:
- ac-1 — MET: The ingest fixtures cover ambiguous rubrics and repeated arrays. The edit tests reject a null value alongside a valid change. Each refusal preserves the earlier record.
  evidence: internal/cli/cli_test.go:1856 — "func TestIngestRefusesAmbiguousAnswer("
  evidence: internal/drafttests/review_test.go:168 — "func TestEditRejectsNullAlongsideValidChanges("
- ac-2 — MET: A staged replacement leaves an open reader on its original snapshot. A waiting writer checks the current path after locking and reopens the file after replacement.
  evidence: internal/session/records_test.go:139 — "func TestCommitRecordsPreservesOpenReaderSnapshot("
  evidence: internal/session/records_test.go:155 — "func TestRecordWritersReopenAfterWaitingForReplacement("
- ac-3 — MET: Review checks the finding against the displayed snapshot under the append lock. A duplicate verdict also checks its target. Reusing an identifier for changed evidence blocks the append.
  evidence: internal/review/review_test.go:913 — "func TestAppendVerdictRefusesReingestedFinding("
  evidence: internal/review/review_test.go:107 — "func TestDuplicateRefusesReusedTargetID("
- ac-4 — MET: The review fixtures cover findings, test drafts and references. Failed prompts preserve the original records. A failed confirmation identifies the decision and the file contains exactly one new decision.
  evidence: internal/review/review_test.go:1049 — "func TestReviewDoesNotActOnFailedPrompts("
  evidence: internal/review/review_test.go:1117 — "func TestReviewReportsSavedDecisionWhenConfirmationFails("
- ac-5 — MET: The export check refuses reserved session filenames in the selected session before writing. Tests include an absent audio file and an ordinary request document beside the timeline.
  evidence: internal/cli/cli.go:1437 — "if reservedOutput(dir, out) {"
  evidence: internal/cli/cli_test.go:1971 — "func TestDocumentOutputPreservesSessionFiles("

Gap audit:
- honoured:
  - A repeated field in an answer or edit invalidates the submission.
    evidence: internal/cli/cli_test.go:1835 — "func TestIngestRefusesRepeatedRecordFields("
    evidence: internal/drafttests/review_test.go:191 — "func TestEditRejectsRepeatedFields("
  - Draft test and code reference replacement both check the locked file for existing human decisions.
    evidence: internal/drafttests/ingest.go:140 — "session.HoldsRecordKind(current, path, "decision")"
    evidence: internal/coderefs/ingest.go:322 — "session.HoldsRecordKind(current, path, "decision")"
  - Identity checks cover both the finding and its proposed duplicate target.
    evidence: internal/review/review.go:444 — "!analyze.SameIdentity(*cur, *shown)"
    evidence: internal/review/review.go:454 — "return check("duplicate target", v.Of)"
- diverged: (none)
- missing: (none)

Scope-condition dispositions:
- cond-2612281448051871 — survived: The local record files keep decisions as appends. A machine answer can replace a proposal only after the guard checks the locked file for existing judgements.
  evidence: internal/session/records.go:142 — "lockRecords(a.Path, os.O_APPEND|os.O_RDWR)"
  evidence: internal/analyze/ingest.go:195 — "session.HoldsRecordKind(current, path, "verdict")"
<!-- abcd-review-end receipt=rcp-8e4f507f677a -->

## Grounds

- pursued: A failed prompt or stale snapshot should never create a verdict. An append without an explicit choice or the disappearance of an earlier review would refute this.
