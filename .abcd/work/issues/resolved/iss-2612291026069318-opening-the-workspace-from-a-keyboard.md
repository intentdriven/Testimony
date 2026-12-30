---
schema_version: 1
id: "iss-2612291026069318"
slug: "opening-the-workspace-from-a-keyboard"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Responsive browser and keyboard checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Offer the session details control when the original workspace control disappears. Keep focus on a retained library selection."
resolution: "Desktop and enlarged keyboard fixtures open a sample and complete a transcript import. Browser workflows check focus after building an existing timeline and transcribing a recording."
impact: fix
resolved_by:
  intent: "itd-2612290948225168"
  spec: "spc-2612290949110170"
---

Opening the workspace from a keyboard action can leave focus on the page body. This happens after accepting a sample, importing from the welcome screen, merging a timeline or finishing recognition.
