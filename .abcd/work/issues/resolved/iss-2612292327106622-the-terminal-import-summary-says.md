---
schema_version: 1
id: "iss-2612292327106622"
slug: "the-terminal-import-summary-says"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cast/cast.go"
remedy: "Distinguish input omitted from the timeline from input retained in the archive and complete export."
resolution: "The import summary identifies the timeline as filtered and names both places where the raw input remains. Verified through the CLI and import tests."
impact: fix
---

The terminal import summary says recorded keystrokes are never imported, although the original cast retains input events and travels with a complete ZIP.
