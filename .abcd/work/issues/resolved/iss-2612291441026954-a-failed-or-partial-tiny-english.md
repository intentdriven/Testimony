---
schema_version: 1
id: "iss-2612291441026954"
slug: "a-failed-or-partial-tiny-english"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/setup.js"
remedy: "Check for an existing file before starting. Publish only checksum-verified bytes without replacing the destination, and remove the temporary file on exit."
resolution: "The copied command uses an isolated temporary file, verifies the complete model before installation, detects an existing file and removes failed transfers. Shell and browser checks cover the success and interruption paths."
impact: fix
resolved_by:
  intent: "itd-2612291337481837"
  spec: "spc-2612291338213868"
---

A failed or partial Tiny English download leaves temporary files in the model folder. An existing incomplete model can cause the copy command to repeat the download and report success without installing it.
