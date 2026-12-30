---
schema_version: 1
id: "iss-2612300002172205"
slug: "model-download-instructions-in-the-cli"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/whispercpp.go"
remedy: "Stage downloads privately, check the result and known model digest before publishing, and preserve any existing destination."
resolution: "The CLI and guide share verified default-model instructions. The installer points to the guide. Tests cover interrupted downloads, occupied paths, digest mismatches, and success. A local transfer with real Tiny English bytes verified, transcribed, merged, and produced a report."
impact: fix
---

Model download instructions in the CLI, installer, and speech guide write directly to the final filename. Interrupted downloads can be mistaken for usable models.
