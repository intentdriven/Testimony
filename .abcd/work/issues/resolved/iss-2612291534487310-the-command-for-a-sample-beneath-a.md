---
schema_version: 1
id: "iss-2612291534487310"
slug: "the-command-for-a-sample-beneath-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/sample.go"
remedy: "Expand the session parent in the invoking shell before changing the working directory."
resolution: "The copied command expands the parent from the selected working directory before changing to the source checkout. A live run using a directory containing a tab opens exactly the new sample with both recordings and all twenty entries."
impact: fix
resolved_by:
  intent: "itd-2612291521091125"
  spec: "spc-2612291521498808"
---

The command for a sample beneath a folder with a control character opens the wrong library under a source build. Its relative parent is resolved from the checkout.
