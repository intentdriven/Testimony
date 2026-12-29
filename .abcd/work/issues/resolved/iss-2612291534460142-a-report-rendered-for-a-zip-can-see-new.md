---
schema_version: 1
id: "iss-2612291534460142"
slug: "a-report-rendered-for-a-zip-can-see-new"
severity: "major"
category: "security"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/export.go"
remedy: "Check the full recognised inventory again after report generation, including added and missing names, before attaching the archive."
resolution: "Before streaming, compare every recognised file against the captured name, identity, size and modification time after rendering. Checks for both request types cover a new or replaced findings file, missing audio and edited timeline."
impact: fix
resolved_by:
  intent: "itd-2612291348207288"
  spec: "spc-2612291348204785"
---

A report rendered for a ZIP can see new findings while the archive still holds the earlier file or no findings. Removing a recording can also break the link list.
