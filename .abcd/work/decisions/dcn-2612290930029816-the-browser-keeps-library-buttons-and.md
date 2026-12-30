---
id: dcn-2612290930029816
slug: the-browser-keeps-library-buttons-and
date: 2026-12-29
door: two-way
risk: low
reverse: "Regenerate the library on each selection and explicitly restore focus, the current marker and the active filter after replacing its rows."
files: ["internal/webui/assets/app.js", "internal/webui/testdata/browser/checks.js"]
---
2026-12-29 — The browser keeps library buttons and search text by session ID while the application, participant and start time match. Refresh retains response order and the focused study. A filter change updates the displayed list immediately.
