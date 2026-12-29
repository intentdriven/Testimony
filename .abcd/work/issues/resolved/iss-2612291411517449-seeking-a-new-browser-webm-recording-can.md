---
schema_version: 1
id: "iss-2612291411517449"
slug: "seeking-a-new-browser-webm-recording-can"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/capture.js"
remedy: "Add a bounded seek index to unindexed, single-track browser recordings on capture and check the frame after a non-zero seek. Leave existing session files unchanged."
resolution: "A bounded index of real keyframes gives a generated browser movie precise seek positions. A non-zero seek displays the expected colour and playback continues."
impact: fix
resolved_by:
  intent: "itd-2612291347570955"
  spec: "spc-2612291347588394"
---

Seeking a new browser WebM recording can show the opening frame, then jump to the end without playing the clip. A controlled recording changes colour at one second. At 1.6 seconds a duration field alone still shows the first colour. An index for the same frames restores seeking.
