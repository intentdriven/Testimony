---
schema_version: 1
id: "iss-2612300147319187"
slug: "an-oversized-transcript-row-an-expanded"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/import.go"
remedy: "Report whether an individual record or a complete file is too large. Keep detailed local paths out of the browser and preserve the original files."
resolution: "Report an input or encoded record over 4 MiB separately from a file or merged timeline over 16 MiB. Reproduced the import and merge failures in the live server and verified clean staging and preserved evidence."
impact: fix
---

An oversized transcript row, an expanded event, and a merged timeline above the file limit all look like invalid times during browser import. The first merge instead reports a recording conflict.
