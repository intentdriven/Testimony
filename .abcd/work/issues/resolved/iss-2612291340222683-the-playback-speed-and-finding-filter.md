---
schema_version: 1
id: "iss-2612291340222683"
slug: "the-playback-speed-and-finding-filter"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.css"
remedy: "Reserve a consistent inset for the down arrow while retaining native selection and a high-contrast fallback."
resolution: "A sized native picker and an inset chevron reserve space for the label and arrow at all tested widths, including enlarged text."
impact: fix
resolved_by:
  intent: "itd-2612291337481837"
  spec: "spc-2612291338213868"
---

The playback speed and finding filter menus leave only ten pixels after their labels and the native arrow sits against the edge on macOS. The two controls are difficult to scan.
