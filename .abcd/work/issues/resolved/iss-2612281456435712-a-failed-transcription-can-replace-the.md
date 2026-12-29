---
schema_version: 1
id: "iss-2612281456435712"
slug: "a-failed-transcription-can-replace-the"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/publication_test.go"
remedy: "Stage media, offsets and speech until recognition succeeds and restore smaller files on final publication failure."
resolution: "Stage media, offsets and speech until recognition succeeds and restore smaller files on final publication failure. Covered by `TestFailedTranscriptionPreservesEvidence`, `TestPublishRollsBackOnFinalRenameFailure`, `TestExternalRecordingPublishedAfterEngineSuccess`."
impact: fix
related_intents: [itd-2612281445280803]
---

A failed transcription can replace the only usable recording.
