---
schema_version: 1
id: "iss-2612292327095476"
slug: "import-can-replace-a-terminal-archive"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/size.go"
remedy: "Check the final retained and imported event IDs against the same normalized speech IDs used by merge, before publishing either file."
resolution: "Import checks the same displayed event IDs as merge. Regression tests cover literal and normalised collisions and verify both saved files remain intact."
impact: fix
---

Import can replace a terminal archive and interactions with records that collide with an existing speech ID. The next merge then fails.
