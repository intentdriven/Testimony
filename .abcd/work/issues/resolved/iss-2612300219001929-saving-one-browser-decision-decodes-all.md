---
schema_version: 1
id: "iss-2612300219001929"
slug: "saving-one-browser-decision-decodes-all"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/library.go"
remedy: "Validate the displayed revision once while holding the current file lock, resolve original IDs there, and return the exact updated history without reading again."
resolution: "Make the verdict under the existing lock after checking the revision. Three paired runs of 500 findings give 4.30 to 2.81 ms median save times. Twelve simultaneous pairs each save one decision, and stale responses keep their conflict status."
impact: fix
---

Saving one browser decision decodes all findings and verifies the same review revision twice. An 8 MB synthetic review takes about 90 ms to save, including the response.
