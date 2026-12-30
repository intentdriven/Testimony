---
schema_version: 1
id: "iss-2612300058471531"
slug: "navigating-away-or-refreshing-repeatedly"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Attach an abort signal to disposable library reads and preserve the list request after a completed save."
resolution: "The superseded Refresh request carries an aborted signal. The same Firefox test verifies both post-save requests remain usable after newer navigation."
impact: fix
---

Navigating away or refreshing repeatedly leaves a superseded manual library scan running through every manifest.
