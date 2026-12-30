---
schema_version: 1
id: "iss-2612281452311335"
slug: "a-relative-home-directory-scatters"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability review, 27 December 2026, item 12"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/cli_test.go"
remedy: "Validate capture and engine options before creating a session."
resolution: "The CLI reports a usage error before creating a session or invoking an engine. An explicit output root remains valid. Checked by `TestCaptureRejectsUnusableDefaults`, `TestTranscribeRefusesBlankEngineArguments`."
impact: fix
related_intents: [itd-2612281445272390]
---

A relative home directory scatters capture folders across projects. An address without `-demo` is ignored. Empty engine arguments reach transcription.
