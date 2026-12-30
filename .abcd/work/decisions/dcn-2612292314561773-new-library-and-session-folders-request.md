---
id: dcn-2612292314561773
slug: new-library-and-session-folders-request
date: 2026-12-29
door: two-way
risk: low
reverse: "Restore the directory creation modes without changing any existing folder."
files: ["internal/session/session.go", "internal/record/record.go"]
---
2026-12-29 — New library and session folders request owner-only permissions. Existing shared directories keep their modes. This applies to the device check, browser, recording, click capture, and sample paths.
