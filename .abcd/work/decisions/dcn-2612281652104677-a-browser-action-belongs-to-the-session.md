---
id: dcn-2612281652104677
slug: a-browser-action-belongs-to-the-session
date: 2026-12-28
door: two-way
risk: low
reverse: "Reload the active session after each operation and restore its selection by record ID."
files: ["internal/webui/assets/app.js", "internal/webui/assets/timeline.js", "internal/webui/assets/findings.js"]
---
2026-12-28 — A browser action belongs to the session and state that start it. Late responses cannot replace a newer selection or review. Selection uses the evidence record identity even when several records share a clock time.
