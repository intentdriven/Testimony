---
schema_version: 1
id: "iss-2612300121228188"
slug: "a-read-only-session-folder-still-gets"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/session/session.go"
remedy: "Check that the destination folder permits staging before processing the evidence and share the read-only check with status."
resolution: "Check folder write and search access as well as file access. The CLI tests cover an absent report, an existing writable report, a first merge, and restored permissions."
impact: fix
---

A read-only session folder still gets merge and report suggestions even when the command cannot stage the output beside its destination.
