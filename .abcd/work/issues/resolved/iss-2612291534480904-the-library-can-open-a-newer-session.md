---
schema_version: 1
id: "iss-2612291534480904"
slug: "the-library-can-open-a-newer-session"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/sample.go"
remedy: "Print the unique sample folder name and explain how to find it and play the recording in the library."
resolution: "The terminal prints the new folder name for library search and points to Watch screen. Repeated sample checks verify that each invitation uses its own session identifier."
impact: fix
resolved_by:
  intent: "itd-2612291521091125"
  spec: "spc-2612291521498808"
---

The library can open a newer session than the sample. Multiple copies have the same visible title and date.
