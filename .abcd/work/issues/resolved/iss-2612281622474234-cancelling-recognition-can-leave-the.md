---
schema_version: 1
id: "iss-2612281622474234"
slug: "cancelling-recognition-can-leave-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/transcribe.go"
remedy: "Ensure cancellation reaches the job Testimony starts and bound any remaining wait for its output streams."
resolution: "A cancellable job starts in its own process group with a bounded wait for pipes. TestNewTranscriptCancelsWrappedRecognizer and a local wrapper trial check release after cancellation. Interactive command-line runs keep their normal interrupt handling."
impact: fix
resolved_by:
  intent: "itd-2612281446379226"
  spec: "spc-2612281448072828"
---

Cancelling recognition can leave the library waiting for a subprocess inheriting the speech engine output pipes. The cancellation trial waits the entire three-second helper lifetime.
