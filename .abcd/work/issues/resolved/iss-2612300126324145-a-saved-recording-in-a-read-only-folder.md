---
schema_version: 1
id: "iss-2612300126324145"
slug: "a-saved-recording-in-a-read-only-folder"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/speech.go"
remedy: "Identify the transcript output separately from a recogniser error and give folder guidance without disclosing a local path."
resolution: "Use the shared destination check and a separate transcript error. The browser names the blocked transcript without returning a local path, then accepts the same recording after restoring access."
impact: fix
---

A saved recording in a read-only folder looks like a failed recognition. The browser omits the blocked transcript destination.
