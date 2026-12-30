---
schema_version: 1
id: "iss-2612292357042930"
slug: "the-installer-labels-a-cli-only-engine"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Name the supported interfaces for both engines in the installer, non-interactive guidance, and installation instructions."
resolution: "Interactive choices identify which interfaces each engine supports. Non-interactive installation points browser users to Speech setup. Offline installer checks cover both."
impact: fix
---

The installer labels a CLI-only engine preferred without explaining that a user who relies on browser transcription still needs the other engine.
