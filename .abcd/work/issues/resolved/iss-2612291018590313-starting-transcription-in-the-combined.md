---
schema_version: 1
id: "iss-2612291018590313"
slug: "starting-transcription-in-the-combined"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Responsive browser and keyboard checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Replace only the transcription action. Transfer its focus to Cancel and restore it on failure."
resolution: "The imported recording test keeps the same visible export link during recognition and after cancellation with an interrupted refresh. The desktop and compact real-engine checks also retain that link."
impact: fix
resolved_by:
  intent: "itd-2612290948225168"
  spec: "spc-2612290949110170"
---

Starting transcription in the combined header removes the existing report link. Cancelling and then losing the connection leaves the link missing even though the recording and interactions still exist.
