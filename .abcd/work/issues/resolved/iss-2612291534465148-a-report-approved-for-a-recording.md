---
schema_version: 1
id: "iss-2612291534465148"
slug: "a-report-approved-for-a-recording"
severity: "major"
category: "security"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/library.go"
remedy: "Bind the recording-only choice to the rendered result for both the preflight and the transfer. Require a fresh selection on conflict."
resolution: "The recording-only request carries its choice into both HEAD and GET. A later timeline causes a conflict before attachment headers or speech. A browser check transcribes from another request while the choice is open."
impact: fix
resolved_by:
  intent: "itd-2612291348207288"
  spec: "spc-2612291348204785"
---

A report approved for a recording without a timeline can include new private speech if another tab transcribes before download.
