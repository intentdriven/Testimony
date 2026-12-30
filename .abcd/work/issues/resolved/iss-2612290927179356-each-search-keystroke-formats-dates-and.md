---
schema_version: 1
id: "iss-2612290927179356"
slug: "each-search-keystroke-formats-dates-and"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local browser library and navigation checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Compute searchable text when a summary arrives and reuse each button across searches. Leave the list in place when all the same rows match."
resolution: "The compact workflow keeps the chosen row through filtering and clearing. The same search takes a median 1 ms. Narrowing to 611, 111 and 11 results then restoring the full list takes 2 ms against 37 ms. Measurements exclude painting."
impact: fix
resolved_by:
  intent: "itd-2612281446367122"
  spec: "spc-2612281448061205"
---

Each search keystroke formats dates and creates new DOM elements for every matching session. Typing a five-letter prefix that matches all 1,500 studies takes a median 132 ms across five trials.
