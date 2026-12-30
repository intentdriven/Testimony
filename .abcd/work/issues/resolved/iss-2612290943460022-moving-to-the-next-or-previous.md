---
schema_version: 1
id: "iss-2612290943460022"
slug: "moving-to-the-next-or-previous"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Browser evidence review and responsive interface checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/timeline.js"
remedy: "Transfer focus to the first row when a focused paging control opens a page. Leave automatic playback and search focus alone."
resolution: "Both directions retain focus in a browser session with 225 utterances. The tests also cover automatic paging and listening while browsing on two screen sizes."
impact: fix
resolved_by:
  intent: "itd-2612281446379396"
  spec: "spc-2612281448080445"
---

Moving to the next or previous transcript page with the keyboard removes the active button and sends focus out of the timeline.
