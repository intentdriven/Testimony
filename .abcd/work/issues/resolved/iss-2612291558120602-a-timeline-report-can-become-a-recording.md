---
schema_version: 1
id: "iss-2612291558120602"
slug: "a-timeline-report-can-become-a-recording"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/export.js"
remedy: "Bind both choices to the expected report type and keep the dialog open if the session changes. Check the type on both the browser preflight and the download."
resolution: "The dialog names its expected report type in the request. Both the preflight and the download reject a different type. The API test removes the saved timeline and the browser checks a visible warning and restored focus without starting either download."
impact: fix
resolved_by:
  intent: "itd-2612291348207288"
  spec: "spc-2612291348204785"
---

A timeline report can become a recording summary if the timeline disappears while Export is open. The report action closes the dialog without checking either the response or the promised format.
