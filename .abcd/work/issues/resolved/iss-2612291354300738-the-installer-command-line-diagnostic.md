---
schema_version: 1
id: "iss-2612291354300738"
slug: "the-installer-command-line-diagnostic"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Use the current formula across the installer and guidance and check each local component independently."
resolution: "The installation hint, command line, speech guide and documentation use the current package name. Isolated tests cover detection, copy and paste, and the verified model download."
impact: fix
resolved_by:
  intent: "itd-2612291337481837"
  spec: "spc-2612291338213868"
---

The installer, command-line diagnostic and interface guide refer to the former Homebrew name for the local speech engine. The setup dialog omits the engine command when the selected model is missing.
