---
schema_version: 1
id: "iss-2612300002162057"
slug: "an-existing-whisperx-on-path-hides-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Include the existing user-local browser engine alongside the CLI engine in the suggested PATH without a second installation."
resolution: "The installer finds a user-local whisper-cli alongside a CLI engine on PATH. The suggested command resolves the browser engine after changing directories in the offline fixture."
impact: fix
---

An existing WhisperX on PATH hides a local whisper-cli when the installer recommends a PATH for a custom destination.
