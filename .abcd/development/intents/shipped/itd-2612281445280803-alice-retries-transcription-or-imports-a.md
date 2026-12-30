---
id: itd-2612281445280803
slug: alice-retries-transcription-or-imports-a
spec_id: spc-2612281448041220
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-1, itd-11]
severity: minor
impact: fix
origin: researcher-authored
production_mode: hand-written
related_issues: [iss-2612281456423609, iss-2612281456435712, iss-2612281456434379, iss-2612281456447298, iss-2612281456446058, iss-2612281456451959, iss-2612281456456985, iss-2612281456468228, iss-2612281456466521, iss-2612281456476054, iss-2612281456475118, iss-2612281456509772, iss-2612281456504881, iss-2609120446227509]
---

# Replace a recording or terminal import without losing evidence

## Press Release

> Alice retries transcription or imports a terminal recording without giving up the earlier session. A failure leaves usable evidence in place. “I can correct the timing without starting a second study,” says Alice.

## Why This Matters

A failed conversion can cost the only recording. A transcript that cannot be merged blocks the next command even when the speech engine succeeds.

## Mechanism

Preflight the inputs, stage the complete replacement under the session lock and check the combined timeline budget before publishing. Interrupting each step reveals partial replacements.

## Scope Conditions

- A local session holds regular evidence files on a writable filesystem. Controlled errors and cancellation are in scope. Power loss and arbitrary outside writers are outside the recovery guarantee. <!-- cond: cond-2612281448048376 -->

## Acceptance Criteria

- **Given** a missing recording, model or unwritable output, **when** Alice runs transcription, **then** the command explains the missing prerequisite before expensive processing.
- **Given** an existing recording, transcript or cast, **when** conversion fails or a later file cannot be replaced, **then** previous usable files remain intact and the failure is reported.
- **Given** a proposed cast or transcript that makes the combined timeline too large, **when** the command checks the new evidence, **then** it stops before publication.
- **Given** a valid cast with clicks already present, **when** Alice imports it, **then** the archived bytes match the parsed input and unrelated interactions remain available.

## Planning basis

This is a retrospective plan for the local work based on `d48237e`. Its criteria describe observable outcomes. The comparison records the evidence and its limits separately.

## Decisions

Keep this intent separate from itd-1. The capture path supplies the original. Retrying a replacement must preserve that original on failure.

## Audit Notes

The fidelity review follows comparison with the working tree.

<!-- abcd-review: INGESTED receipt=rcp-a2afff7a6834 -->
Fidelity review — receipt rcp-a2afff7a6834 (verifier intent-auditor gpt-6).

Provenance: intent-auditor@gpt-6 · rubric_hash sha256:b81f033fe3ed82e2df7be84d53db417ca891ebc280b11f85a53501dfdc4007c2 · prompt_hash sha256:6741d6ca827446c267ed6bc95ae0d3a164a91b2be0b0e2011ba2921c8f37364d
Input attestations: diff:d48237e to local worktree, binary git diffs per cited path in sorted order including untracked files@sha256:2eae6852591e297766abc85b4d6b62c46256ea74d9f34d77b059da3b68555a79; snapshot:Local working files cited in this review, each once in sorted path order@sha256:04b7cc380107b45f8f86bff3a2a14d8491dff4b47bce4d2f2e9e81b245edf0c2;

Acceptance rollup: MET 3 · MET_WITH_CONCERNS 1 · NOT_MET 0 · INCONCLUSIVE 0

Per-criterion verdicts:
- ac-1 — MET_WITH_CONCERNS: The command checks the recording and destination before conversion. It resolves a missing or empty local whisper.cpp model at this stage. WhisperX manages its own model and may report a missing model only when recognition starts.
  evidence: internal/transcribe/transcribe.go:157 — "opts.Model, err = resolveModel(opts.Model)"
  evidence: internal/transcribe/publication_test.go:201 — "func TestExternalRecordingChecksDestinationsBeforeProbing("
- ac-2 — MET: The converter works in a staging directory. A final rename failure restores previous files and removes a newly created offset. The cast test compares the whole session with its earlier snapshot after archive publication fails.
  evidence: internal/transcribe/publication_test.go:178 — "func TestPublishRollsBackOnFinalRenameFailure("
  evidence: internal/cast/cast_test.go:780 — "func TestImportRestoresInteractionsIfArchivePublicationFails("
- ac-3 — MET: Both commands check the size of the merged timeline before publishing. The check counts the proposed records together with readable existing evidence, including the extra digits of event identifiers.
  evidence: internal/transcribe/transcribe.go:217 — "timeline.CheckTranscriptionSize(opts.SessionDir, man, utts)"
  evidence: internal/cast/write.go:58 — "timeline.CheckImportSize(dir, t0, prior.sized, records)"
- ac-4 — MET: Import copies the scanned stream as it reads. A later change to the source cannot add bytes to the archive. The mixed recording fixture checks retained clicks and inputs byte for byte.
  evidence: internal/cast/cast_test.go:757 — "func TestArchiveUsesTheBytesScanned("
  evidence: internal/cast/cast_test.go:684 — "wantKept := []string{foreign[0], foreign[1], foreign[3], foreign[4], foreign[5]}"

Gap audit:
- honoured:
  - A failed conversion leaves the earlier audio, offset and transcript in place. A second writer cannot run during an active transcription.
    evidence: internal/transcribe/transcribe_test.go:839 — "func TestEmptyConversionDoesNotReplaceSession("
    evidence: internal/transcribe/publication_test.go:271 — "func TestOverlappingTranscriptionsRefuseSecondWriter("
- diverged:
  - The local model check applies to whisper.cpp. WhisperX receives the model choice at recognition time.
    evidence: internal/transcribe/transcribe.go:156 — "if engine == EngineWhisperCpp {"
    evidence: internal/transcribe/transcribe.go:200 — "segs, err = runWhisperX(bin, wav, opts)"
- missing:
  - The browser checks for cancellation before publication. A command line interrupt between file replacements has no equivalent recovery check.
    evidence: internal/transcribe/transcribe.go:231 — "if err := ctx.Err()"
    evidence: internal/session/publication.go:43 — "defer func() {"

Scope-condition dispositions:
- cond-2612281448048376 — narrowed: The local tests cover errors returned during publication. Command line transcription uses a background context and publication restores earlier files on return. The evidence does not establish recovery from an interrupt between renames.
  narrowing: Recovery covers returned errors and cancellation observed before publication. Interruption during a sequence of file replacements remains unverified.
  evidence: internal/transcribe/transcribe.go:62 — "return run(context.Background(), opts, false)"
  evidence: internal/session/publication.go:54 — "restoreErr = os.Rename(backup, dst)"
<!-- abcd-review-end receipt=rcp-a2afff7a6834 -->

## Grounds

- pursued: A failed retry should leave the earlier session readable. A different recording checksum or a combined timeline that cannot be merged after success would refute this.
