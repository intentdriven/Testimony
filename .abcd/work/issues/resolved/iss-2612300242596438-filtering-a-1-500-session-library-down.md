---
schema_version: 1
id: "iss-2612300242596438"
slug: "filtering-a-1-500-session-library-down"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Update only rows that enter, leave, or change position. Keep matching buttons connected and preserve the server order on refresh."
resolution: "The focused row stays connected. In Chromium, narrowing 1,500 synthetic sessions to 1,484 and clearing the query takes 1.1 ms against 23.1 ms with full replacement, medians of nine runs including layout. Thirteen refreshes with replacements, reorders, and removals preserve focus and all 104 result sets."
impact: fix
---

Filtering a 1,500-session library down by 16 entries and clearing the filter detaches the other 1,484 buttons twice. Even the retained focused row receives two blur events.
