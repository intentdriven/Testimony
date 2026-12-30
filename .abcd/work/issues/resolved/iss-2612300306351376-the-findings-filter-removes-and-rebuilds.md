---
schema_version: 1
id: "iss-2612300306351376"
slug: "the-findings-filter-removes-and-rebuilds"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/findings.js"
remedy: "Reuse connected review cards for retained results and discard only those leaving the list."
resolution: "The shared list updater keeps matching cards connected. Filtering 900 synthetic findings to 891 and back removes 9 cards rather than 1,791. Median elapsed time including layout across seven Chromium trials is 2.1 ms against 75.5 ms."
impact: fix
---

The findings filter removes and rebuilds every card for each change. A round trip through 891 and 900 results removes 1,791 cards and takes 75.5 ms in the synthetic browser check.
