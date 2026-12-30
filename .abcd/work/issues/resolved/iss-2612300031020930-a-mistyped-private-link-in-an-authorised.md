---
schema_version: 1
id: "iss-2612300031020930"
slug: "a-mistyped-private-link-in-an-authorised"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/ui.js"
remedy: "Verify replacement credentials before saving them and keep the current tab usable when verification fails."
resolution: "The delayed-link Firefox case and an independent tab check cover rejected replacements, valid server changes, reloaded tabs and disabled storage. The original tab can still use the library."
impact: fix
---

A mistyped private link in an authorised tab replaces working access before the server accepts the new link. The user can still record but saving fails.
