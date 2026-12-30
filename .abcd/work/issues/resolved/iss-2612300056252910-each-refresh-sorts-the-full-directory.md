---
schema_version: 1
id: "iss-2612300056252910"
slug: "each-refresh-sorts-the-full-directory"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/library.go"
remedy: "Read entries in bounded batches, allow cancellation between batches, and order only visible sessions by time and name."
resolution: "Batch directory reads and sort only session summaries. The mixed 32-session and 4,096-file case allocates 582,748 bytes per scan versus 891,613. With 512 sessions alone this is 822,874 versus 1,078,683. Both live response comparisons preserve order."
impact: fix
---

Each Refresh sorts the full directory and reserves a summary even for every unrelated file. A 32-session folder with 4,096 other files allocates 891,613 bytes per request before any details are opened.
