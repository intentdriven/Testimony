---
schema_version: 1
id: "iss-2612281457597830"
slug: "a-finding-on-another-page-or-at-a-tied"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Installation and local interface review, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/testdata/browser/checks.js"
remedy: "Select by cited evidence ID across filters and page boundaries."
resolution: "The browser fixture follows an exact quote across pages and checks simultaneous entries."
impact: fix
related_intents: [itd-2612281446379396]
---

A finding on another page or at a tied timestamp can select the wrong evidence.
