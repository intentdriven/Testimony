---
id: itd-2612281446377500
slug: alice-records-narration-in-the-browser
spec_id: spc-2612281448078386
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2612281446367122, itd-2612281445280803]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
related_issues: [iss-2612281457550719, iss-2612281457558350, iss-2612281457564454, iss-2612281457565064]
---

# Record, import and recover audio in the local browser

## Press Release

> Alice records narration in the browser or imports existing media, speech and events. If a save fails, they can download the recording. “I can keep the audio even when the library is unavailable,” says Alice.

## Why This Matters

A browser is convenient for recording but a failed save could cost an entire session. Imported event logs also need an explicit time origin.

## Mechanism

Capture into a recoverable local WAV and let the existing session pipeline validate imported files together. Comparing a downloaded recovery copy with the saved audio exposes lost samples.

## Scope Conditions

- The tab stays open until the recording is saved or downloaded. Microphone permission and format support depend on the browser. Screen recording stays with the macOS command. <!-- cond: cond-2612281448076338 -->

## Acceptance Criteria

- **Given** a permitted microphone, **when** Alice starts and stops recording, **then** a level meter and timer accompany recording and the saved session contains playable local audio.
- **Given** a failed save while the tab stays open, **when** Alice downloads the recovery WAV, **then** its samples match the subsequent successful save.
- **Given** supported media or a transcript and interactions with their origin, **when** Alice imports the session with a signed audio offset, **then** a separate session preserves the source files and aligns playback to the evidence.
- **Given** incomplete or inconsistent files, **when** Alice submits an import, **then** the library retains its earlier contents without a partial session.

## Planning basis

This is a retrospective plan for the local work based on `d48237e`. Its criteria describe observable outcomes. The comparison records the evidence and its limits separately.

## Decisions

Keep this intent separate from itd-2612281446367122. Library browsing is read-only until an explicit action. Media capture and recovery require permission and failure handling.

## Audit Notes

The fidelity review follows comparison with the working tree.

<!-- abcd-review: INGESTED receipt=rcp-b90cd0dfa733 -->
Fidelity review — receipt rcp-b90cd0dfa733 (verifier intent-auditor gpt-6).

Provenance: intent-auditor@gpt-6 · rubric_hash sha256:b81f033fe3ed82e2df7be84d53db417ca891ebc280b11f85a53501dfdc4007c2 · prompt_hash sha256:80258d865e4f62876dd72b16d702a11d98b6ccc80776ef6831482240dd1e2cc9
Input attestations: diff:d48237e to local worktree, binary git diffs per cited path in sorted order including untracked files@sha256:907777c1da266fc4580fd80cc0b76a468c5c41cbc1c81f85b00cf72c143d2f2a; snapshot:Local working files cited in this review, each once in sorted path order@sha256:d9a76f1c11308adbda69fcb998658c49d0416843e5524fb85655b5f5e9d5ae9e;

Acceptance rollup: MET 4 · MET_WITH_CONCERNS 0 · NOT_MET 0 · INCONCLUSIVE 0

Per-criterion verdicts:
- ac-1 — MET: Incoming microphone blocks update elapsed time and peak level. The simulated microphone trial starts and stops a take, saves it and checks that playback advances.
  evidence: internal/webui/assets/capture.js:171 — "el('span', 'live'), timer, level"
  evidence: internal/webui/testdata/browser/checks.js:139 — "+get('seek').value > 0.1, 'audio playback'"
- ac-2 — MET: After a forced save failure the open tab offers a WAV built from the recorded samples. The browser compares every downloaded byte with the subsequent successful save.
  evidence: internal/webui/assets/capture.js:266 — "new Blob([wavHeader(audio.size), audio]"
  evidence: internal/webui/testdata/browser/checks.js:136 — "backup.every((b, i) => b === original[i])"
- ac-3 — MET: Import creates a fresh directory for copies of the chosen files. The offset tests cover both signs and check the speech time on the session clock. Playback subtracts that offset when seeking.
  evidence: internal/webui/import.go:51 — "os.MkdirTemp(l.opts.Root, "session-")"
  evidence: internal/webui/speech_test.go:227 — "data.Timeline[0].T != 0.1+tc.offset"
- ac-4 — MET: Only a validated import publishes its manifest. The incomplete import test rejects missing origins, malformed records, invalid offsets and incomplete samples without leaving a directory.
  evidence: internal/webui/import.go:83 — "session.Publish(dir, stage, append(files, session.ManifestFile)...)"
  evidence: internal/webui/import_test.go:119 — "len(dirs) != 0"

Gap audit:
- honoured:
  - The browser preserves samples in the native WAV format and converts a stereo fixture to mono. The player seeks within the recording using the session offset.
    evidence: internal/webui/testdata/browser/checks.js:186 — "imported.every((b, i) => b === original[i])"
    evidence: internal/webui/assets/timeline.js:215 — "Math.max(0, now - offset)"
- diverged: (none)
- missing: (none)

Scope-condition dispositions:
- cond-2612281448076338 — survived: The tab holds the audio until save or recovery. The trial uses a simulated microphone and browser decoding. Physical devices and suspension remain untested. Screen capture stays with the macOS command.
  evidence: docs/how-to/use-the-local-interface.md:36 — "The browser holds the recording in memory until you save."
  evidence: .abcd/development/research/2026-12-28-local-interface-checks.md:66 — "Physical microphones, device suspension, Safari and mobile hardware"
<!-- abcd-review-end receipt=rcp-b90cd0dfa733 -->

## Grounds

- pursued: The same recording should be available from a successful save or a recovery download. Missing samples, a changed clock or a half-created session would disprove this.
