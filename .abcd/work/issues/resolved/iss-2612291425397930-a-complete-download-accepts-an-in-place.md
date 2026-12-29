---
schema_version: 1
id: "iss-2612291425397930"
slug: "a-complete-download-accepts-an-in-place"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/export.go"
remedy: "Check file metadata before and after streaming review files. Allow a genuine append without including it in the snapshot."
resolution: "The ZIP stream checks size and modification time for every review file. A same-length edit aborts the transfer and appending a verdict leaves the original snapshot intact."
impact: fix
resolved_by:
  intent: "itd-2612291348207288"
  spec: "spc-2612291348204785"
---

A complete download accepts an in-place edit of the same length in a review file after the archive begins. This differs from a normal verdict appended during transfer.
