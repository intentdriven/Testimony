---
schema_version: 1
id: "iss-2612300248197196"
slug: "terminal-titles-and-hyperlink"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/display.go"
remedy: "Hide complete terminal metadata sequences in the same display layer as colour controls. Preserve normal labels, incomplete text, and the original recording files."
resolution: "One display filter omits complete OSC and CSI controls. The redacted listing test passes in reports, model requests, issue drafts, and the local browser. Ten control shapes cover titles, labels, split and nested input. The cast, interaction, and timeline files match byte for byte."
impact: fix
---

Terminal titles and hyperlink destinations appear as text in browser events, model requests, reports, and issue drafts. A directory listing can expose a path that the participant never sees.
