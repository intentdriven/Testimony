---
id: dcn-2612281652119455
slug: the-command-line-shows-the-actual-signed
date: 2026-12-28
door: two-way
risk: low
reverse: "Keep full precision in the session record and use a shorter offset display in command output."
files: ["internal/session/clock.go", "internal/cast/cast.go", "internal/transcribe/transcribe.go"]
---
2026-12-28 — The command line shows the actual signed recording offset, with at least two decimal places. Terminal imports show the applied milliseconds. Speech replay uses the saved offset, including finer corrections.
