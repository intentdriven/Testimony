---
schema_version: 1
id: "iss-2612291018236798"
slug: "opening-the-session-sends-the-player"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Browser evidence review and responsive interface checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/library.go"
remedy: "Keep the saved evidence and analysis input intact. Exclude the word array from each speech row only in the browser view."
resolution: "TestBrowserTimelineLeavesWordAlignmentInEvidence verifies text, speaker, span, saved evidence and analysis. Five alternating pairs reduce the synthetic response from 9,978,079 to 3,855,855 bytes and median handler time from 192 to 134 ms. Both event-only controls retain their exact sizes."
impact: fix
resolved_by:
  intent: "itd-2612281446367122"
  spec: "spc-2612281448061205"
---

Opening the session sends the player every individual word alignment even though it uses utterance spans. For 30,000 utterances with eight time marks apiece the response contains over six megabytes of unused data.
