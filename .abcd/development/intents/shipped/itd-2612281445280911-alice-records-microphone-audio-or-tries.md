---
id: itd-2612281445280911
slug: alice-records-microphone-audio-or-tries
spec_id: spc-2612281448036625
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-1, itd-10]
severity: minor
impact: fix
origin: researcher-authored
production_mode: hand-written
related_issues: [iss-2612281451034532, iss-2612281452121874, iss-2612281452129832, iss-2612281452130289, iss-2612281456412883, iss-2612281456415485, iss-2612281456427518, iss-2612281458018739, iss-2612281513047075]
---

# Finish a recording with the right clock and complete events

## Press Release

> Alice records microphone audio or tries the click-only demo and sees which evidence each collects. When capture ends, the next command uses the saved session. “My first click lines up with what I said,” says Alice.

## Why This Matters

A device probe can take longer than the action being studied. A late stop or an unclosed event file makes the final report unreliable.

## Mechanism

Resolve devices before setting the shared clock, coordinate recorder shutdown and keep writes separate from slow responses. Timing probes and a blocked response can show any remaining coupling.

## Scope Conditions

- Managed microphone and screen capture use macOS recording tools. The built-in demonstration works without microphone access. <!-- cond: cond-2612281448038532 -->

## Acceptance Criteria

- **Given** a slow device probe, **when** recording begins, **then** the manifest clock describes capture start and includes no device discovery delay.
- **Given** a microphone and optional video recorder, **when** Alice stops capture, **then** both receive a stop request before either is awaited.
- **Given** a live demo with several event batches, **when** the client is slow or capture stops, **then** complete lines remain readable, both streams close and a competing evidence update reports a busy session.
- **Given** a demo without a microphone, **when** Alice reads the next steps, **then** the instructions distinguish optional external narration from managed recording.

## Planning basis

This is a retrospective plan for the local work based on `d48237e`. Its criteria describe observable outcomes. The comparison records the evidence and its limits separately.

## Decisions

Keep this intent separate from itd-1. The launcher provides capture. The timing and resource guarantees here are independently testable corrections.

## Audit Notes

The fidelity review follows comparison with the working tree.

<!-- abcd-review: INGESTED receipt=rcp-649116b906d2 -->
Fidelity review — receipt rcp-649116b906d2 (verifier intent-auditor gpt-6).

Provenance: intent-auditor@gpt-6 · rubric_hash sha256:b81f033fe3ed82e2df7be84d53db417ca891ebc280b11f85a53501dfdc4007c2 · prompt_hash sha256:fd4244d312faacad753fcbf1351ab399ec97866d0cc6bf4ba4d1e89ef6c2788c
Input attestations: diff:d48237e to local worktree, binary git diffs per cited path in sorted order including untracked files@sha256:1fad273e28de3f979feb58f4d26a76a57a8433882f07e2ed8e2e7be9a6b0321d; snapshot:Local working files cited in this review, each once in sorted path order@sha256:49c2c8272f89d576d5406f6dab3facf51d3037785da112ec71587a83560ade1b;

Acceptance rollup: MET 4 · MET_WITH_CONCERNS 0 · NOT_MET 0 · INCONCLUSIVE 0

Per-criterion verdicts:
- ac-1 — MET: Device discovery finishes before the clock is read for the capture session. This records session start. It does not measure the first audio sample.
  evidence: internal/record/record.go:178 — "prepareDevices(opts.Out, recorders)"
  evidence: internal/record/record.go:188 — "session.Create(opts.Out, time.Now(), session.Manifest{"
- ac-2 — MET: Both signal calls return before either grace period begins. The simulated recording test delays screen dispatch beyond the microphone grace period and checks for premature escalation.
  evidence: internal/record/record.go:632 — "sent.Wait()"
  evidence: internal/record/record_test.go:1867 — "microphone killed before the screen received its stop request"
- ac-3 — MET: The demo closes both streams under the append lock and sends responses outside it. The live trial checks contention and the batch tests check complete lines.
  evidence: internal/demo/demo.go:187 — "errors.Join(s.interactions.Close(), s.rawEvents.Close())"
  evidence: .abcd/development/research/2026-12-27-first-run-review.md:117 — "active-session lock, stops the server and runs the printed commands."
- ac-4 — MET: The instructions explain how to add external narration and when to skip transcription entirely.
  evidence: internal/demo/demo.go:147 — "To include voice, start an external recorder"
  evidence: internal/demo/demo.go:156 — "For clicks alone, skip transcription."

Gap audit:
- honoured:
  - A validated event batch uses one append and preserves complete lines on a short write.
    evidence: .abcd/development/research/2026-12-27-performance-review.md:35 — "One append covers a validated batch and preserves complete lines on a short write."
  - A stalled response leaves the append lock available for shutdown.
    evidence: internal/demo/capture_perf_test.go:51 — "response holds the lock needed to close the streams"
  - Each recorder requests an interrupt before the shared barrier releases either wait.
    evidence: internal/record/record.go:628 — "_ = c.p.Signal(syscall.SIGINT)"
    evidence: internal/record/record.go:633 — "waitForStop(c, grace)"
  - The manifest uses the session creation time. The recorder starts afterwards.
    evidence: internal/session/session.go:116 — "m.T0EpochMS = now.UnixMilli()"
    evidence: internal/record/record.go:224 — "children, err = start(dir, recorders, opts.Log)"
  - A successful delayed device probe brackets the saved session clock between discovery and recorder output. The test uses synthetic processes.
    evidence: internal/record/record_test.go:1923 — "func TestRunAnchorsSessionAfterSuccessfulDeviceDiscovery"
    evidence: internal/record/record_test.go:1991 — "man.T0EpochMS < probed || man.T0EpochMS > recording"
- diverged: (none)
- missing: (none)

Scope-condition dispositions:
- cond-2612281448038532 — survived: The microphone and screen recorders require macOS. The independent demo captures clicks without voice. Physical recording devices were outside the local trial.
  evidence: internal/record/platform.go:17 — "microphone capture is unavailable on this platform (macOS only for now)"
  evidence: internal/demo/demo.go:146 — "The demo captures clicks and inputs. Voice is optional."
<!-- abcd-review-end receipt=rcp-649116b906d2 -->

## Grounds

- pursued: Device setup and a delayed client should not shift the clock or prevent shutdown. An early origin or an open file after finalisation would disprove this.
