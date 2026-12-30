---
id: dcn-2612292323492172
slug: use-a-private-link-per-browser-server
date: 2026-12-29
door: two-way
risk: high
reverse: "Change the launch and tab access flow together, retaining the requirement that library requests are authorized."
files: ["internal/webui/server.go", "internal/webui/assets/ui.js", "internal/cli/terminal.go"]
---
2026-12-29 — Use a private link per browser server run. Unlock the tab that opens it and use separate links for individual media and downloads. The automatic browser opener gets a short-lived, one-use link to keep the reusable link out of its arguments.
