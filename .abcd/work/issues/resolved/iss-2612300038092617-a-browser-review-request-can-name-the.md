---
schema_version: 1
id: "iss-2612300038092617"
slug: "a-browser-review-request-can-name-the"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/library.go"
remedy: "Require one unambiguous decision object and reject duplicate decoded field names before reading or writing a review."
resolution: "Both the browser handler and production CLI tests refuse the conflicting verdict and leave the prior revision intact. An unambiguous decision still saves."
impact: fix
---

A browser review request can name the verdict or finding twice with different values. The later value silently wins.
